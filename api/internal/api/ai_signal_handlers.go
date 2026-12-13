package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
	"uuid"

	"github.com/labstack/echo/v5"
	"github.com/tradermemos/api/internal/auth"
	"github.com/tradermemos/api/internal/ocr"
)

type aiSignalDTO struct {
	ID                   string          `json:"id"`
	AccountID            string          `json:"account_id,omitempty"`
	SetupID              string          `json:"setup_id,omitempty"`
	ConvertedTradeID     string          `json:"converted_trade_id,omitempty"`
	Symbol               string          `json:"symbol"`
	Market               string          `json:"market"`
	Direction            string          `json:"direction"`
	Timeframe            string          `json:"timeframe"`
	Status               string          `json:"status"`
	EntryPrice           *float64        `json:"entry_price,omitempty"`
	StopLoss             *float64        `json:"stop_loss,omitempty"`
	TakeProfit           *float64        `json:"take_profit,omitempty"`
	RiskReward           *float64        `json:"risk_reward,omitempty"`
	ConfidenceScore      *float64        `json:"confidence_score,omitempty"`
	ConfidenceLabel      string          `json:"confidence_label"`
	Reasoning            string          `json:"reasoning"`
	MarketContext        string          `json:"market_context"`
	NewsContext          string          `json:"news_context"`
	EconomicEventContext string          `json:"economic_event_context"`
	Invalidation         string          `json:"invalidation"`
	ExpiresAt            string          `json:"expires_at,omitempty"`
	Model                string          `json:"model,omitempty"`
	SourceContext        json.RawMessage `json:"source_context,omitempty"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`
}

type aiSignalPerformanceDTO struct {
	TotalSignals          int64                         `json:"total_signals"`
	ConvertedSignals      int64                         `json:"converted_signals"`
	LinkedClosedTrades    int64                         `json:"linked_closed_trades"`
	ActiveSignals         int64                         `json:"active_signals"`
	DraftSignals          int64                         `json:"draft_signals"`
	MissedSignals         int64                         `json:"missed_signals"`
	InvalidatedSignals    int64                         `json:"invalidated_signals"`
	ExpiredSignals        int64                         `json:"expired_signals"`
	ConversionRate        *float64                      `json:"conversion_rate,omitempty"`
	WinRate               *float64                      `json:"win_rate,omitempty"`
	TotalPnl              float64                       `json:"total_pnl"`
	AveragePnl            *float64                      `json:"average_pnl,omitempty"`
	TotalR                float64                       `json:"total_r"`
	AverageR              *float64                      `json:"average_r,omitempty"`
	BestTrade             *aiSignalPerformanceTradeDTO  `json:"best_trade,omitempty"`
	WorstTrade            *aiSignalPerformanceTradeDTO  `json:"worst_trade,omitempty"`
	ByMarket              []aiSignalPerformanceGroupDTO `json:"by_market"`
	ByDirection           []aiSignalPerformanceGroupDTO `json:"by_direction"`
	ByTimeframe           []aiSignalPerformanceGroupDTO `json:"by_timeframe"`
	ConfidenceCalibration []aiSignalConfidenceBucketDTO `json:"confidence_calibration"`
}

type aiSignalPerformanceTradeDTO struct {
	SignalID string   `json:"signal_id"`
	TradeID  string   `json:"trade_id"`
	Symbol   string   `json:"symbol"`
	Pnl      float64  `json:"pnl"`
	R        *float64 `json:"r,omitempty"`
}

type aiSignalPerformanceGroupDTO struct {
	Key        string   `json:"key"`
	Signals    int64    `json:"signals"`
	Converted  int64    `json:"converted"`
	Trades     int64    `json:"trades"`
	WinRate    *float64 `json:"win_rate,omitempty"`
	TotalPnl   float64  `json:"total_pnl"`
	AveragePnl *float64 `json:"average_pnl,omitempty"`
	TotalR     float64  `json:"total_r"`
	AverageR   *float64 `json:"average_r,omitempty"`
	wins       int64
	rTrades    int64
}

type aiSignalConfidenceBucketDTO struct {
	Label      string   `json:"label"`
	Signals    int64    `json:"signals"`
	Trades     int64    `json:"trades"`
	WinRate    *float64 `json:"win_rate,omitempty"`
	AveragePnl *float64 `json:"average_pnl,omitempty"`
	AverageR   *float64 `json:"average_r,omitempty"`
	wins       int64
	totalPnl   float64
	totalR     float64
	rTrades    int64
}

type aiSignalBody struct {
	AccountID            *string                `json:"account_id"`
	SetupID              *string                `json:"setup_id"`
	ConvertedTradeID     *string                `json:"converted_trade_id"`
	Symbol               *string                `json:"symbol"`
	Market               *string                `json:"market"`
	Direction            *string                `json:"direction"`
	Timeframe            *string                `json:"timeframe"`
	Status               *string                `json:"status"`
	EntryPrice           *float64               `json:"entry_price"`
	StopLoss             *float64               `json:"stop_loss"`
	TakeProfit           *float64               `json:"take_profit"`
	RiskReward           *float64               `json:"risk_reward"`
	ConfidenceScore      *float64               `json:"confidence_score"`
	ConfidenceLabel      *string                `json:"confidence_label"`
	Reasoning            *string                `json:"reasoning"`
	MarketContext        *string                `json:"market_context"`
	NewsContext          *string                `json:"news_context"`
	EconomicEventContext *string                `json:"economic_event_context"`
	Invalidation         *string                `json:"invalidation"`
	ExpiresAt            *string                `json:"expires_at"`
	SourceContext        map[string]interface{} `json:"source_context"`
}

type aiSignalGenerateBody struct {
	AccountID            string `json:"account_id"`
	SetupID              string `json:"setup_id"`
	Symbol               string `json:"symbol"`
	Market               string `json:"market"`
	Direction            string `json:"direction"`
	Timeframe            string `json:"timeframe"`
	Context              string `json:"context"`
	NewsContext          string `json:"news_context"`
	EconomicEventContext string `json:"economic_event_context"`
}

func (s *Server) aiSignalRoutes(g *echo.Group) {
	g.GET("/ai-signals", s.handleListAISignals)
	g.GET("/ai-signals/performance", s.handleAISignalPerformance)
	g.POST("/ai-signals", s.handleCreateAISignal)
	g.POST("/ai-signals/generate", s.handleGenerateAISignal)
	g.PATCH("/ai-signals/:id", s.handlePatchAISignal)
	g.DELETE("/ai-signals/:id", s.handleDeleteAISignal)
}

func (s *Server) handleListAISignals(c *echo.Context) error {
	if s.deps.DB == nil {
		return contentDBUnavailable()
	}
	rows, err := s.deps.DB.QueryContext(c.Request().Context(), s.contentSQL(`
		SELECT id, account_id, setup_id, converted_trade_id, symbol, market, direction, timeframe, status,
			entry_price, stop_loss, take_profit, risk_reward, confidence_score, confidence_label,
			reasoning, market_context, news_context, economic_event_context, invalidation, expires_at,
			model, source_context, created_at, updated_at
		FROM ai_signals
		WHERE user_id = ?
		ORDER BY created_at DESC
		LIMIT 200
	`), auth.UserID(c))
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not list AI signals", nil)
	}
	defer rows.Close()
	out := []aiSignalDTO{}
	for rows.Next() {
		dto, err := scanAISignal(rows)
		if err != nil {
			return Fail(http.StatusInternalServerError, "internal", "could not read AI signal", nil)
		}
		out = append(out, dto)
	}
	if err := rows.Err(); err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not read AI signals", nil)
	}
	return c.JSON(http.StatusOK, out)
}

func (s *Server) handleAISignalPerformance(c *echo.Context) error {
	if s.deps.DB == nil {
		return contentDBUnavailable()
	}
	rows, err := s.deps.DB.QueryContext(c.Request().Context(), s.contentSQL(`
		SELECT
			s.id, s.symbol, s.market, s.direction, s.timeframe, s.status, s.confidence_label, s.confidence_score,
			t.id, t.status, t.net_pnl, t.r_multiple
		FROM ai_signals s
		LEFT JOIN trades t ON t.id = s.converted_trade_id AND t.user_id = s.user_id
		WHERE s.user_id = ?
		ORDER BY s.created_at DESC
	`), auth.UserID(c))
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load AI signal performance", nil)
	}
	defer rows.Close()

	stats := newAISignalPerformanceAccumulator()
	for rows.Next() {
		var row aiSignalPerformanceRow
		var tradeID, tradeStatus sql.NullString
		var pnl, r, confidence sql.NullFloat64
		if err := rows.Scan(&row.SignalID, &row.Symbol, &row.Market, &row.Direction, &row.Timeframe, &row.SignalStatus, &row.ConfidenceLabel, &confidence, &tradeID, &tradeStatus, &pnl, &r); err != nil {
			return Fail(http.StatusInternalServerError, "internal", "could not read AI signal performance", nil)
		}
		row.ConfidenceScore = floatPtr(confidence)
		row.TradeID = tradeID.String
		row.TradeStatus = tradeStatus.String
		row.NetPnl = floatPtr(pnl)
		row.RMultiple = floatPtr(r)
		stats.add(row)
	}
	if err := rows.Err(); err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not read AI signal performance", nil)
	}
	return c.JSON(http.StatusOK, stats.dto())
}

func (s *Server) handleCreateAISignal(c *echo.Context) error {
	if s.deps.DB == nil {
		return contentDBUnavailable()
	}
	var in aiSignalBody
	if err := c.Bind(&in); err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "invalid body", nil)
	}
	dto, err := s.insertAISignal(c, auth.UserID(c), uuid.New().String(), normalizeAISignalBody(in, nil), "", "", nil)
	if err != nil {
		return aiSignalWriteErr(err)
	}
	return c.JSON(http.StatusCreated, dto)
}

func (s *Server) handlePatchAISignal(c *echo.Context) error {
	if s.deps.DB == nil {
		return contentDBUnavailable()
	}
	existing, err := s.getAISignal(c, auth.UserID(c), c.Param("id"))
	if errors.Is(err, sql.ErrNoRows) {
		return Fail(http.StatusNotFound, "not_found", "AI signal not found", nil)
	}
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load AI signal", nil)
	}
	var in aiSignalBody
	if err := c.Bind(&in); err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "invalid body", nil)
	}
	body := normalizeAISignalBody(in, &existing)
	dto, err := s.updateAISignal(c, auth.UserID(c), c.Param("id"), body)
	if err != nil {
		return aiSignalWriteErr(err)
	}
	return c.JSON(http.StatusOK, dto)
}

func (s *Server) handleDeleteAISignal(c *echo.Context) error {
	res, err := s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(`
		DELETE FROM ai_signals WHERE id = ? AND user_id = ?
	`), c.Param("id"), auth.UserID(c))
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not delete AI signal", nil)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Fail(http.StatusNotFound, "not_found", "AI signal not found", nil)
	}
	return c.NoContent(http.StatusNoContent)
}

func (s *Server) handleGenerateAISignal(c *echo.Context) error {
	if s.deps.DB == nil {
		return contentDBUnavailable()
	}
	var in aiSignalGenerateBody
	if err := c.Bind(&in); err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "invalid body", nil)
	}
	cfg := s.effectiveAISignalConfig(c.Request().Context())
	if !cfg.Ready() {
		return Fail(http.StatusBadRequest, "ai_unavailable", "AI Signals is disabled or missing API settings", nil)
	}
	prompt := buildAISignalPrompt(cfg, in)
	generated, err := callAISignalModelHTTP(c.Request().Context(), cfg, prompt)
	if err != nil {
		return Fail(http.StatusBadGateway, "ai_unavailable", "AI signal provider failed", map[string]any{"detail": err.Error()})
	}
	source := map[string]interface{}{
		"request": map[string]string{
			"symbol": in.Symbol, "market": in.Market, "direction": in.Direction, "timeframe": in.Timeframe,
		},
	}
	body := aiSignalBody{
		AccountID:            strPtr(in.AccountID),
		SetupID:              strPtr(in.SetupID),
		Symbol:               strPtr(firstNonEmpty(generated.Symbol, in.Symbol)),
		Market:               strPtr(firstNonEmpty(generated.Market, in.Market)),
		Direction:            strPtr(generated.Direction),
		Timeframe:            strPtr(firstNonEmpty(generated.Timeframe, in.Timeframe)),
		Status:               strPtr("draft"),
		EntryPrice:           generated.EntryPrice,
		StopLoss:             generated.StopLoss,
		TakeProfit:           generated.TakeProfit,
		RiskReward:           generated.RiskReward,
		ConfidenceScore:      generated.ConfidenceScore,
		ConfidenceLabel:      strPtr(generated.ConfidenceLabel),
		Reasoning:            strPtr(generated.Reasoning),
		MarketContext:        strPtr(generated.MarketContext),
		NewsContext:          strPtr(generated.NewsContext),
		EconomicEventContext: strPtr(generated.EconomicEventContext),
		Invalidation:         strPtr(generated.Invalidation),
		ExpiresAt:            strPtr(generated.ExpiresAt),
		SourceContext:        source,
	}
	dto, err := s.insertAISignal(c, auth.UserID(c), uuid.New().String(), normalizeAISignalBody(body, nil), cfg.Model, prompt, source)
	if err != nil {
		return aiSignalWriteErr(err)
	}
	return c.JSON(http.StatusCreated, dto)
}

func aiSignalWriteErr(err error) error {
	if errors.Is(err, errInvalidAISignal) {
		return Fail(http.StatusBadRequest, "bad_request", err.Error(), nil)
	}
	return Fail(http.StatusInternalServerError, "internal", "could not save AI signal", nil)
}

var errInvalidAISignal = errors.New("invalid AI signal")

func cleanAISignalText(v string, max int) string {
	v = strings.TrimSpace(v)
	if len(v) > max {
		v = v[:max]
	}
	return strings.TrimSpace(v)
}

func strPtr(v string) *string {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return &v
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func validAISignalStatus(v string) bool {
	switch v {
	case "draft", "active", "expired", "invalidated", "converted", "missed":
		return true
	default:
		return false
	}
}

func validAISignalDirection(v string) bool {
	return v == "" || v == "long" || v == "short"
}

func normalizeAISignalBody(in aiSignalBody, existing *aiSignalDTO) aiSignalBody {
	text := func(p *string, fallback string, max int) *string {
		if p != nil {
			return strPtr(cleanAISignalText(*p, max))
		}
		if existing != nil {
			return strPtr(fallback)
		}
		return nil
	}
	out := aiSignalBody{
		AccountID:            text(in.AccountID, existingString(existing, "account"), 80),
		SetupID:              text(in.SetupID, existingString(existing, "setup"), 80),
		ConvertedTradeID:     text(in.ConvertedTradeID, existingString(existing, "trade"), 80),
		Symbol:               text(in.Symbol, existingString(existing, "symbol"), 40),
		Market:               text(in.Market, existingString(existing, "market"), 40),
		Direction:            text(in.Direction, existingString(existing, "direction"), 20),
		Timeframe:            text(in.Timeframe, existingString(existing, "timeframe"), 30),
		Status:               text(in.Status, existingString(existing, "status"), 30),
		EntryPrice:           in.EntryPrice,
		StopLoss:             in.StopLoss,
		TakeProfit:           in.TakeProfit,
		RiskReward:           in.RiskReward,
		ConfidenceScore:      in.ConfidenceScore,
		ConfidenceLabel:      text(in.ConfidenceLabel, existingString(existing, "confidence"), 60),
		Reasoning:            text(in.Reasoning, existingString(existing, "reasoning"), 8000),
		MarketContext:        text(in.MarketContext, existingString(existing, "market_context"), 4000),
		NewsContext:          text(in.NewsContext, existingString(existing, "news_context"), 4000),
		EconomicEventContext: text(in.EconomicEventContext, existingString(existing, "economic"), 4000),
		Invalidation:         text(in.Invalidation, existingString(existing, "invalidation"), 3000),
		ExpiresAt:            text(in.ExpiresAt, existingString(existing, "expires"), 80),
		SourceContext:        in.SourceContext,
	}
	if existing != nil {
		if out.EntryPrice == nil {
			out.EntryPrice = existing.EntryPrice
		}
		if out.StopLoss == nil {
			out.StopLoss = existing.StopLoss
		}
		if out.TakeProfit == nil {
			out.TakeProfit = existing.TakeProfit
		}
		if out.RiskReward == nil {
			out.RiskReward = existing.RiskReward
		}
		if out.ConfidenceScore == nil {
			out.ConfidenceScore = existing.ConfidenceScore
		}
	}
	return out
}

func existingString(existing *aiSignalDTO, field string) string {
	if existing == nil {
		return ""
	}
	switch field {
	case "account":
		return existing.AccountID
	case "setup":
		return existing.SetupID
	case "trade":
		return existing.ConvertedTradeID
	case "symbol":
		return existing.Symbol
	case "market":
		return existing.Market
	case "direction":
		return existing.Direction
	case "timeframe":
		return existing.Timeframe
	case "status":
		return existing.Status
	case "confidence":
		return existing.ConfidenceLabel
	case "reasoning":
		return existing.Reasoning
	case "market_context":
		return existing.MarketContext
	case "news_context":
		return existing.NewsContext
	case "economic":
		return existing.EconomicEventContext
	case "invalidation":
		return existing.Invalidation
	case "expires":
		return existing.ExpiresAt
	default:
		return ""
	}
}

func (s *Server) insertAISignal(c *echo.Context, userID, id string, in aiSignalBody, model, prompt string, source map[string]interface{}) (aiSignalDTO, error) {
	if err := validateAISignalBody(in); err != nil {
		return aiSignalDTO{}, err
	}
	sourceJSON := "{}"
	if source != nil {
		if raw, err := json.Marshal(source); err == nil {
			sourceJSON = string(raw)
		}
	} else if in.SourceContext != nil {
		if raw, err := json.Marshal(in.SourceContext); err == nil {
			sourceJSON = string(raw)
		}
	}
	_, err := s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(`
		INSERT INTO ai_signals (
			id, user_id, account_id, setup_id, converted_trade_id, symbol, market, direction, timeframe, status,
			entry_price, stop_loss, take_profit, risk_reward, confidence_score, confidence_label, reasoning,
			market_context, news_context, economic_event_context, invalidation, expires_at, model, prompt_snapshot, source_context
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`), id, userID, emptyNil(in.AccountID), emptyNil(in.SetupID), emptyNil(in.ConvertedTradeID), deref(in.Symbol), deref(in.Market), strings.ToLower(deref(in.Direction)), deref(in.Timeframe), derefDefault(in.Status, "draft"), in.EntryPrice, in.StopLoss, in.TakeProfit, in.RiskReward, in.ConfidenceScore, deref(in.ConfidenceLabel), deref(in.Reasoning), deref(in.MarketContext), deref(in.NewsContext), deref(in.EconomicEventContext), deref(in.Invalidation), emptyNil(in.ExpiresAt), model, prompt, sourceJSON)
	if err != nil {
		return aiSignalDTO{}, err
	}
	return s.getAISignal(c, userID, id)
}

func (s *Server) updateAISignal(c *echo.Context, userID, id string, in aiSignalBody) (aiSignalDTO, error) {
	if err := validateAISignalBody(in); err != nil {
		return aiSignalDTO{}, err
	}
	_, err := s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(`
		UPDATE ai_signals SET
			account_id = ?, setup_id = ?, converted_trade_id = ?, symbol = ?, market = ?, direction = ?, timeframe = ?, status = ?,
			entry_price = ?, stop_loss = ?, take_profit = ?, risk_reward = ?, confidence_score = ?, confidence_label = ?,
			reasoning = ?, market_context = ?, news_context = ?, economic_event_context = ?, invalidation = ?, expires_at = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND user_id = ?
	`), emptyNil(in.AccountID), emptyNil(in.SetupID), emptyNil(in.ConvertedTradeID), deref(in.Symbol), deref(in.Market), strings.ToLower(deref(in.Direction)), deref(in.Timeframe), derefDefault(in.Status, "draft"), in.EntryPrice, in.StopLoss, in.TakeProfit, in.RiskReward, in.ConfidenceScore, deref(in.ConfidenceLabel), deref(in.Reasoning), deref(in.MarketContext), deref(in.NewsContext), deref(in.EconomicEventContext), deref(in.Invalidation), emptyNil(in.ExpiresAt), id, userID)
	if err != nil {
		return aiSignalDTO{}, err
	}
	return s.getAISignal(c, userID, id)
}

func validateAISignalBody(in aiSignalBody) error {
	symbol := deref(in.Symbol)
	if symbol == "" {
		return fmt.Errorf("%w: symbol is required", errInvalidAISignal)
	}
	status := derefDefault(in.Status, "draft")
	if !validAISignalStatus(status) {
		return fmt.Errorf("%w: status is invalid", errInvalidAISignal)
	}
	dir := strings.ToLower(deref(in.Direction))
	if !validAISignalDirection(dir) {
		return fmt.Errorf("%w: direction must be long or short", errInvalidAISignal)
	}
	if in.ConfidenceScore != nil && (*in.ConfidenceScore < 0 || *in.ConfidenceScore > 100) {
		return fmt.Errorf("%w: confidence_score must be between 0 and 100", errInvalidAISignal)
	}
	return nil
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func derefDefault(p *string, fallback string) string {
	if p == nil || strings.TrimSpace(*p) == "" {
		return fallback
	}
	return strings.TrimSpace(*p)
}

func emptyNil(p *string) any {
	if p == nil || strings.TrimSpace(*p) == "" {
		return nil
	}
	return strings.TrimSpace(*p)
}

func (s *Server) getAISignal(c *echo.Context, userID, id string) (aiSignalDTO, error) {
	return scanAISignal(s.deps.DB.QueryRowContext(c.Request().Context(), s.contentSQL(`
		SELECT id, account_id, setup_id, converted_trade_id, symbol, market, direction, timeframe, status,
			entry_price, stop_loss, take_profit, risk_reward, confidence_score, confidence_label,
			reasoning, market_context, news_context, economic_event_context, invalidation, expires_at,
			model, source_context, created_at, updated_at
		FROM ai_signals
		WHERE id = ? AND user_id = ?
	`), id, userID))
}

func scanAISignal(scanner interface{ Scan(dest ...any) error }) (aiSignalDTO, error) {
	var dto aiSignalDTO
	var accountID, setupID, tradeID, expiresAt, source sql.NullString
	var entry, sl, tp, rr, conf sql.NullFloat64
	if err := scanner.Scan(&dto.ID, &accountID, &setupID, &tradeID, &dto.Symbol, &dto.Market, &dto.Direction, &dto.Timeframe, &dto.Status, &entry, &sl, &tp, &rr, &conf, &dto.ConfidenceLabel, &dto.Reasoning, &dto.MarketContext, &dto.NewsContext, &dto.EconomicEventContext, &dto.Invalidation, &expiresAt, &dto.Model, &source, &dto.CreatedAt, &dto.UpdatedAt); err != nil {
		return dto, err
	}
	dto.AccountID = accountID.String
	dto.SetupID = setupID.String
	dto.ConvertedTradeID = tradeID.String
	dto.EntryPrice = floatPtr(entry)
	dto.StopLoss = floatPtr(sl)
	dto.TakeProfit = floatPtr(tp)
	dto.RiskReward = floatPtr(rr)
	dto.ConfidenceScore = floatPtr(conf)
	dto.ExpiresAt = expiresAt.String
	if source.Valid && strings.TrimSpace(source.String) != "" {
		dto.SourceContext = json.RawMessage(source.String)
	}
	return dto, nil
}

type aiSignalPerformanceRow struct {
	SignalID        string
	TradeID         string
	Symbol          string
	Market          string
	Direction       string
	Timeframe       string
	SignalStatus    string
	TradeStatus     string
	ConfidenceLabel string
	ConfidenceScore *float64
	NetPnl          *float64
	RMultiple       *float64
}

type aiSignalPerformanceAccumulator struct {
	summary   aiSignalPerformanceDTO
	markets   map[string]*aiSignalPerformanceGroupDTO
	dirs      map[string]*aiSignalPerformanceGroupDTO
	frames    map[string]*aiSignalPerformanceGroupDTO
	conf      map[string]*aiSignalConfidenceBucketDTO
	winTrades int64
	rTrades   int64
	best      *aiSignalPerformanceTradeDTO
	worst     *aiSignalPerformanceTradeDTO
}

func newAISignalPerformanceAccumulator() *aiSignalPerformanceAccumulator {
	out := &aiSignalPerformanceAccumulator{
		markets: map[string]*aiSignalPerformanceGroupDTO{},
		dirs:    map[string]*aiSignalPerformanceGroupDTO{},
		frames:  map[string]*aiSignalPerformanceGroupDTO{},
		conf:    map[string]*aiSignalConfidenceBucketDTO{},
	}
	out.summary.ByMarket = []aiSignalPerformanceGroupDTO{}
	out.summary.ByDirection = []aiSignalPerformanceGroupDTO{}
	out.summary.ByTimeframe = []aiSignalPerformanceGroupDTO{}
	out.summary.ConfidenceCalibration = []aiSignalConfidenceBucketDTO{}
	return out
}

func (a *aiSignalPerformanceAccumulator) add(row aiSignalPerformanceRow) {
	a.summary.TotalSignals++
	switch row.SignalStatus {
	case "converted":
		a.summary.ConvertedSignals++
	case "active":
		a.summary.ActiveSignals++
	case "draft":
		a.summary.DraftSignals++
	case "missed":
		a.summary.MissedSignals++
	case "invalidated":
		a.summary.InvalidatedSignals++
	case "expired":
		a.summary.ExpiredSignals++
	}

	market := normalizedGroupKey(row.Market, "Unknown")
	direction := normalizedGroupKey(row.Direction, "Unspecified")
	timeframe := normalizedGroupKey(row.Timeframe, "Unspecified")
	confidence := normalizedGroupKey(row.ConfidenceLabel, "Unlabeled")
	for _, group := range []*aiSignalPerformanceGroupDTO{
		a.group(a.markets, market),
		a.group(a.dirs, direction),
		a.group(a.frames, timeframe),
	} {
		group.Signals++
		if row.SignalStatus == "converted" {
			group.Converted++
		}
	}
	a.confidence(confidence).Signals++

	if row.TradeID == "" || row.TradeStatus != "closed" || row.NetPnl == nil {
		return
	}
	pnl := *row.NetPnl
	a.summary.LinkedClosedTrades++
	if pnl > 0 {
		a.winTrades++
	}
	a.summary.TotalPnl += pnl
	if row.RMultiple != nil {
		a.summary.TotalR += *row.RMultiple
		a.rTrades++
	}
	trade := aiSignalPerformanceTradeDTO{
		SignalID: row.SignalID,
		TradeID:  row.TradeID,
		Symbol:   row.Symbol,
		Pnl:      pnl,
		R:        row.RMultiple,
	}
	if a.best == nil || pnl > a.best.Pnl {
		copy := trade
		a.best = &copy
	}
	if a.worst == nil || pnl < a.worst.Pnl {
		copy := trade
		a.worst = &copy
	}
	for _, group := range []*aiSignalPerformanceGroupDTO{
		a.group(a.markets, market),
		a.group(a.dirs, direction),
		a.group(a.frames, timeframe),
	} {
		group.addTrade(pnl, row.RMultiple)
	}
	a.confidence(confidence).addTrade(pnl, row.RMultiple)
}

func (a *aiSignalPerformanceAccumulator) group(groups map[string]*aiSignalPerformanceGroupDTO, key string) *aiSignalPerformanceGroupDTO {
	if g := groups[key]; g != nil {
		return g
	}
	g := &aiSignalPerformanceGroupDTO{Key: key}
	groups[key] = g
	return g
}

func (a *aiSignalPerformanceAccumulator) confidence(label string) *aiSignalConfidenceBucketDTO {
	if g := a.conf[label]; g != nil {
		return g
	}
	g := &aiSignalConfidenceBucketDTO{Label: label}
	a.conf[label] = g
	return g
}

func (a *aiSignalPerformanceAccumulator) dto() aiSignalPerformanceDTO {
	out := a.summary
	out.ConversionRate = ratioPtr(out.ConvertedSignals, out.TotalSignals)
	out.WinRate = ratioPtr(a.winTrades, out.LinkedClosedTrades)
	out.AveragePnl = avgPtr(out.TotalPnl, out.LinkedClosedTrades)
	out.AverageR = avgPtr(out.TotalR, a.rTrades)
	out.BestTrade = a.best
	out.WorstTrade = a.worst
	out.ByMarket = finalizeAISignalGroups(a.markets)
	out.ByDirection = finalizeAISignalGroups(a.dirs)
	out.ByTimeframe = finalizeAISignalGroups(a.frames)
	out.ConfidenceCalibration = finalizeAISignalConfidence(a.conf)
	return out
}

func (g *aiSignalPerformanceGroupDTO) addTrade(pnl float64, r *float64) {
	g.Trades++
	if pnl > 0 {
		g.wins++
	}
	g.TotalPnl += pnl
	if r != nil {
		g.TotalR += *r
		g.rTrades++
	}
}

func (g *aiSignalConfidenceBucketDTO) addTrade(pnl float64, r *float64) {
	g.Trades++
	if pnl > 0 {
		g.wins++
	}
	g.totalPnl += pnl
	if r != nil {
		g.totalR += *r
		g.rTrades++
	}
}

func finalizeAISignalGroups(groups map[string]*aiSignalPerformanceGroupDTO) []aiSignalPerformanceGroupDTO {
	out := make([]aiSignalPerformanceGroupDTO, 0, len(groups))
	for _, raw := range groups {
		g := *raw
		g.WinRate = ratioPtr(g.wins, g.Trades)
		g.AveragePnl = avgPtr(g.TotalPnl, g.Trades)
		g.AverageR = avgPtr(g.TotalR, g.rTrades)
		out = append(out, g)
	}
	sortAISignalGroups(out)
	return out
}

func finalizeAISignalConfidence(groups map[string]*aiSignalConfidenceBucketDTO) []aiSignalConfidenceBucketDTO {
	out := make([]aiSignalConfidenceBucketDTO, 0, len(groups))
	for _, raw := range groups {
		g := *raw
		g.WinRate = ratioPtr(g.wins, g.Trades)
		g.AveragePnl = avgPtr(g.totalPnl, g.Trades)
		g.AverageR = avgPtr(g.totalR, g.rTrades)
		out = append(out, g)
	}
	sortAISignalConfidence(out)
	return out
}

func normalizedGroupKey(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func ratioPtr(n, d int64) *float64 {
	if d <= 0 {
		return nil
	}
	v := float64(n) / float64(d) * 100
	return &v
}

func avgPtr(total float64, count int64) *float64 {
	if count <= 0 {
		return nil
	}
	v := total / float64(count)
	return &v
}

func sortAISignalGroups(items []aiSignalPerformanceGroupDTO) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Trades != items[j].Trades {
			return items[i].Trades > items[j].Trades
		}
		if items[i].Signals != items[j].Signals {
			return items[i].Signals > items[j].Signals
		}
		return items[i].Key < items[j].Key
	})
}

func sortAISignalConfidence(items []aiSignalConfidenceBucketDTO) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Trades != items[j].Trades {
			return items[i].Trades > items[j].Trades
		}
		if items[i].Signals != items[j].Signals {
			return items[i].Signals > items[j].Signals
		}
		return items[i].Label < items[j].Label
	})
}

func floatPtr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	out := v.Float64
	return &out
}

type aiSignalGenerated struct {
	Symbol               string   `json:"symbol"`
	Market               string   `json:"market"`
	Direction            string   `json:"direction"`
	Timeframe            string   `json:"timeframe"`
	EntryPrice           *float64 `json:"entry_price"`
	StopLoss             *float64 `json:"stop_loss"`
	TakeProfit           *float64 `json:"take_profit"`
	RiskReward           *float64 `json:"risk_reward"`
	ConfidenceScore      *float64 `json:"confidence_score"`
	ConfidenceLabel      string   `json:"confidence_label"`
	Reasoning            string   `json:"reasoning"`
	MarketContext        string   `json:"market_context"`
	NewsContext          string   `json:"news_context"`
	EconomicEventContext string   `json:"economic_event_context"`
	Invalidation         string   `json:"invalidation"`
	ExpiresAt            string   `json:"expires_at"`
}

func buildAISignalPrompt(cfg ocr.VisionConfig, in aiSignalGenerateBody) string {
	system := strings.TrimSpace(cfg.CustomPrompt)
	if system == "" {
		system = defaultAISignalPrompt
	}
	return system + "\n\nReturn JSON only with this shape: {\"symbol\":\"\",\"market\":\"\",\"direction\":\"long|short\",\"timeframe\":\"\",\"entry_price\":0,\"stop_loss\":0,\"take_profit\":0,\"risk_reward\":0,\"confidence_score\":0,\"confidence_label\":\"low|medium|high\",\"reasoning\":\"\",\"market_context\":\"\",\"news_context\":\"\",\"economic_event_context\":\"\",\"invalidation\":\"\",\"expires_at\":\"ISO-8601 or empty\"}.\n\nContext:\n" +
		"Symbol: " + cleanAISignalText(in.Symbol, 40) + "\n" +
		"Market: " + cleanAISignalText(in.Market, 40) + "\n" +
		"Preferred direction if supplied: " + cleanAISignalText(in.Direction, 20) + "\n" +
		"Timeframe: " + cleanAISignalText(in.Timeframe, 30) + "\n" +
		"Trader context: " + cleanAISignalText(in.Context, 6000) + "\n" +
		"News context: " + cleanAISignalText(in.NewsContext, 3000) + "\n" +
		"Economic event context: " + cleanAISignalText(in.EconomicEventContext, 3000)
}

func callAISignalModelHTTP(ctx context.Context, cfg ocr.VisionConfig, prompt string) (aiSignalGenerated, error) {
	type message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	body := map[string]interface{}{
		"model":           strings.TrimSpace(cfg.Model),
		"messages":        []message{{Role: "user", Content: prompt}},
		"temperature":     0.2,
		"response_format": map[string]string{"type": "json_object"},
	}
	if body["model"] == "" {
		body["model"] = "gpt-4o-mini"
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return aiSignalGenerated{}, err
	}
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return aiSignalGenerated{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.APIKey))
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 90 * time.Second}
	}
	res, err := client.Do(req)
	if err != nil {
		return aiSignalGenerated{}, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return aiSignalGenerated{}, err
	}
	if res.StatusCode >= 300 {
		return aiSignalGenerated{}, fmt.Errorf("AI provider %s: %s", res.Status, string(raw))
	}
	var api struct {
		Choices []struct {
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &api); err != nil {
		return aiSignalGenerated{}, err
	}
	if api.Error != nil && api.Error.Message != "" {
		return aiSignalGenerated{}, errors.New(api.Error.Message)
	}
	if len(api.Choices) == 0 {
		return aiSignalGenerated{}, errors.New("empty AI response")
	}
	var content string
	if err := json.Unmarshal(api.Choices[0].Message.Content, &content); err != nil {
		content = string(api.Choices[0].Message.Content)
	}
	content = strings.TrimSpace(content)
	if start, end := strings.Index(content, "{"), strings.LastIndex(content, "}"); start >= 0 && end > start {
		content = content[start : end+1]
	}
	var out aiSignalGenerated
	if err := json.Unmarshal([]byte(content), &out); err != nil {
		return aiSignalGenerated{}, err
	}
	out.Symbol = strings.ToUpper(cleanAISignalText(firstNonEmpty(out.Symbol), 40))
	out.Market = strings.ToLower(cleanAISignalText(out.Market, 40))
	out.Direction = strings.ToLower(cleanAISignalText(out.Direction, 20))
	out.Timeframe = cleanAISignalText(out.Timeframe, 30)
	out.ConfidenceLabel = cleanAISignalText(out.ConfidenceLabel, 60)
	out.Reasoning = cleanAISignalText(out.Reasoning, 8000)
	out.MarketContext = cleanAISignalText(out.MarketContext, 4000)
	out.NewsContext = cleanAISignalText(out.NewsContext, 4000)
	out.EconomicEventContext = cleanAISignalText(out.EconomicEventContext, 4000)
	out.Invalidation = cleanAISignalText(out.Invalidation, 3000)
	out.ExpiresAt = cleanAISignalText(out.ExpiresAt, 80)
	return out, nil
}
