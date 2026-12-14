package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/labstack/echo/v5"
	"github.com/tradermemos/api/internal/auth"
	"github.com/tradermemos/api/internal/importer"
	"github.com/tradermemos/api/internal/store"
)

// A trade webhook is a secret URL that TradingView alerts post to. Each message
// is stored as one fill on the account the webhook belongs to.

const (
	tradeWebhookPath      = "/api/v1/public/webhooks/tradingview/"
	tradeWebhookMaxBody   = 8 << 10
	tradeWebhookMaxSymbol = 32
)

func (s *Server) tradeWebhookRoutes(g *echo.Group) {
	g.GET("/trade-webhooks", s.handleListTradeWebhooks)
	g.POST("/trade-webhooks", s.handleCreateTradeWebhook)
	g.DELETE("/trade-webhooks/:id", s.handleDeleteTradeWebhook)
}

// The path parameter is named "hook" so the request logger redacts it.
func (s *Server) publicTradeWebhookRoutes(g *echo.Group) {
	g.POST("/webhooks/tradingview/:hook", s.handleTradingViewWebhook)
}

type tradeWebhookDTO struct {
	ID             string `json:"id"`
	AccountID      string `json:"account_id"`
	CreatedAt      int64  `json:"created_at"`
	LastReceivedAt int64  `json:"last_received_at"`
	LastOK         bool   `json:"last_ok"`
	LastMessage    string `json:"last_message"`
	// Path is only returned when the webhook is created; the secret in it is
	// not stored and cannot be shown again.
	Path string `json:"path,omitempty"`
}

func hashWebhookToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", sum)
}

func (s *Server) handleListTradeWebhooks(c *echo.Context) error {
	rows, err := s.deps.DB.QueryContext(c.Request().Context(), s.contentSQL(
		`SELECT id, account_id, created_at, last_received_at, last_ok, last_message
		FROM trade_webhooks WHERE user_id = ? ORDER BY created_at DESC`), auth.UserID(c))
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not list webhooks", nil)
	}
	defer rows.Close()
	out := []tradeWebhookDTO{}
	for rows.Next() {
		var w tradeWebhookDTO
		var ok int
		if err := rows.Scan(&w.ID, &w.AccountID, &w.CreatedAt, &w.LastReceivedAt, &ok, &w.LastMessage); err != nil {
			return Fail(http.StatusInternalServerError, "internal", "could not list webhooks", nil)
		}
		w.LastOK = ok == 1
		out = append(out, w)
	}
	if err := rows.Err(); err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not list webhooks", nil)
	}
	return c.JSON(http.StatusOK, out)
}

// handleCreateTradeWebhook makes the account's webhook, replacing any earlier
// one so a leaked URL can be revoked by creating a new one.
func (s *Server) handleCreateTradeWebhook(c *echo.Context) error {
	ctx := c.Request().Context()
	uid := auth.UserID(c)
	var in struct {
		AccountID string `json:"account_id"`
	}
	if err := c.Bind(&in); err != nil || in.AccountID == "" {
		return Fail(http.StatusBadRequest, "bad_request", "account_id is required", nil)
	}
	if err := s.assertAccount(ctx, uid, in.AccountID); err != nil {
		return Fail(http.StatusNotFound, "not_found", "account not found", nil)
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not create webhook", nil)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	w := tradeWebhookDTO{
		ID: uuid.New().String(), AccountID: in.AccountID, CreatedAt: time.Now().Unix(),
		Path: tradeWebhookPath + token,
	}
	if _, err := s.deps.DB.ExecContext(ctx, s.contentSQL(
		`DELETE FROM trade_webhooks WHERE user_id = ? AND account_id = ?`), uid, in.AccountID); err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not replace webhook", nil)
	}
	if _, err := s.deps.DB.ExecContext(ctx, s.contentSQL(
		`INSERT INTO trade_webhooks (id, user_id, account_id, token_hash, created_at) VALUES (?, ?, ?, ?, ?)`),
		w.ID, uid, w.AccountID, hashWebhookToken(token), w.CreatedAt); err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not create webhook", nil)
	}
	return c.JSON(http.StatusCreated, w)
}

func (s *Server) handleDeleteTradeWebhook(c *echo.Context) error {
	res, err := s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(
		`DELETE FROM trade_webhooks WHERE id = ? AND user_id = ?`), c.Param("id"), auth.UserID(c))
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not delete webhook", nil)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return Fail(http.StatusNotFound, "not_found", "webhook not found", nil)
	}
	return c.NoContent(http.StatusNoContent)
}

func (s *Server) handleTradingViewWebhook(c *echo.Context) error {
	// TradingView gives up after three seconds; a fill that has arrived is
	// saved even if it hangs up first.
	ctx := context.WithoutCancel(c.Request().Context())

	var id, userID, accountID string
	err := s.deps.DB.QueryRowContext(ctx, s.contentSQL(
		`SELECT id, user_id, account_id FROM trade_webhooks WHERE token_hash = ?`),
		hashWebhookToken(c.Param("hook"))).Scan(&id, &userID, &accountID)
	if errors.Is(err, sql.ErrNoRows) {
		return Fail(http.StatusNotFound, "not_found", "unknown webhook", nil)
	}
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load webhook", nil)
	}

	record := func(ok bool, message string) {
		flag := 0
		if ok {
			flag = 1
		}
		if _, err := s.deps.DB.ExecContext(ctx, s.contentSQL(
			`UPDATE trade_webhooks SET last_received_at = ?, last_ok = ?, last_message = ? WHERE id = ?`),
			time.Now().Unix(), flag, message, id); err != nil {
			c.Logger().Warn("record webhook result failed", "err", err)
		}
	}

	body, err := io.ReadAll(io.LimitReader(c.Request().Body, tradeWebhookMaxBody+1))
	if err != nil || len(body) > tradeWebhookMaxBody {
		record(false, "Message could not be read or is too long.")
		return Fail(http.StatusBadRequest, "bad_request", "message could not be read or is too long", nil)
	}
	fill, err := parseWebhookFill(body, time.Now())
	if err != nil {
		record(false, err.Error())
		return Fail(http.StatusBadRequest, "bad_request", err.Error(), nil)
	}

	var committed importer.CommitResult
	err = store.InTx(ctx, s.deps.Store, func(q store.Querier) error {
		var err error
		committed, err = importer.Commit(ctx, q, userID, accountID, sql.NullString{},
			importer.ParseResult{Executions: []importer.ParsedExecution{fill}, Format: "executions"})
		return err
	})
	if err != nil {
		c.Logger().Warn("save webhook fill failed", "err", err)
		record(false, "The trade could not be saved.")
		return Fail(http.StatusInternalServerError, "internal", "could not save the trade", nil)
	}

	summary := fmt.Sprintf("%s %s %s at %s", strings.ToUpper(fill.Side),
		strconv.FormatFloat(fill.Quantity, 'f', -1, 64), fill.Symbol,
		strconv.FormatFloat(fill.Price, 'f', -1, 64))
	if committed.Inserted == 0 {
		summary += " (already saved)"
	}
	record(true, summary)
	return c.JSON(http.StatusOK, map[string]int{"inserted": committed.Inserted, "skipped": committed.Skipped})
}

// webhookText accepts a JSON string or number: quoting TradingView placeholders
// is what keeps an unfilled one from breaking the whole message.
type webhookText string

func (t *webhookText) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*t = webhookText(strings.TrimSpace(s))
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return fmt.Errorf("expected text or a number")
	}
	*t = webhookText(n.String())
	return nil
}

type webhookMessage struct {
	Symbol         webhookText `json:"symbol"`
	Side           webhookText `json:"side"`
	Quantity       webhookText `json:"quantity"`
	Price          webhookText `json:"price"`
	Time           webhookText `json:"time"`
	InstrumentType webhookText `json:"instrument_type"`
	Commission     webhookText `json:"commission"`
}

// parseWebhookFill reads one alert message. Errors are shown to the account
// owner, so they say what to fix in the alert.
func parseWebhookFill(body []byte, now time.Time) (importer.ParsedExecution, error) {
	var fill importer.ParsedExecution
	var m webhookMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return fill, errors.New("The alert message is not valid JSON. Copy the message template again.")
	}
	for _, v := range []webhookText{m.Symbol, m.Side, m.Quantity, m.Price, m.Time} {
		if strings.Contains(string(v), "{{") {
			return fill, fmt.Errorf("TradingView did not fill in %s. The strategy placeholders only work on strategy alerts.", v)
		}
	}
	fill.Symbol = strings.ToUpper(importer.StripExchangePrefix(string(m.Symbol)))
	if fill.Symbol == "" || len(fill.Symbol) > tradeWebhookMaxSymbol {
		return fill, errors.New("symbol is missing or too long.")
	}
	fill.Side = importer.ParseSideToken(string(m.Side))
	if fill.Side == "" {
		return fill, errors.New("side must be buy or sell.")
	}
	positive := func(v webhookText) (float64, bool) {
		n, err := strconv.ParseFloat(string(v), 64)
		return n, err == nil && n > 0 && !math.IsInf(n, 0)
	}
	var ok bool
	if fill.Quantity, ok = positive(m.Quantity); !ok {
		return fill, errors.New("quantity must be a number above 0.")
	}
	if fill.Price, ok = positive(m.Price); !ok {
		return fill, errors.New("price must be a number above 0.")
	}
	if m.Commission != "" {
		n, err := strconv.ParseFloat(string(m.Commission), 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return fill, errors.New("commission must be a number.")
		}
		fill.Commission = math.Abs(n)
	}
	fill.ExecutedAt = now.UTC().Truncate(time.Second)
	if m.Time != "" {
		at, err := time.Parse(time.RFC3339, string(m.Time))
		if err != nil {
			return fill, errors.New("time must look like 2026-01-31T14:30:00Z. Use {{timenow}}.")
		}
		fill.ExecutedAt = at.UTC()
	}
	if m.InstrumentType == "" {
		fill.InstrumentType = importer.TradingViewInstrumentType(fill.Symbol)
	} else {
		fill.InstrumentType = importer.ParseInstrumentType(string(m.InstrumentType), fill.Symbol)
	}
	if fill.InstrumentType != "future" {
		fill.Multiplier = importer.DefaultMultiplier(fill.InstrumentType)
	}
	return fill, nil
}
