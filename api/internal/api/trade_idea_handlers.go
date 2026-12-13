package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/labstack/echo/v5"
	"github.com/tradermemos/api/internal/auth"
)

type tradeIdeaDTO struct {
	ID               string    `json:"id"`
	AccountID        string    `json:"account_id,omitempty"`
	SetupID          string    `json:"setup_id,omitempty"`
	SourceNoteID     string    `json:"source_note_id,omitempty"`
	ConvertedTradeID string    `json:"converted_trade_id,omitempty"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	Body             string    `json:"body"`
	Symbol           string    `json:"symbol"`
	Market           string    `json:"market"`
	Direction        string    `json:"direction"`
	Timeframe        string    `json:"timeframe"`
	Session          string    `json:"session"`
	Status           string    `json:"status"`
	PlannedFor       string    `json:"planned_for"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type tradeIdeaBody struct {
	AccountID        *string `json:"account_id"`
	SetupID          *string `json:"setup_id"`
	SourceNoteID     *string `json:"source_note_id"`
	ConvertedTradeID *string `json:"converted_trade_id"`
	Title            *string `json:"title"`
	Description      *string `json:"description"`
	Body             *string `json:"body"`
	Symbol           *string `json:"symbol"`
	Market           *string `json:"market"`
	Direction        *string `json:"direction"`
	Timeframe        *string `json:"timeframe"`
	Session          *string `json:"session"`
	Status           *string `json:"status"`
	PlannedFor       *string `json:"planned_for"`
}

func (s *Server) tradeIdeaRoutes(g *echo.Group) {
	g.GET("/trade-ideas", s.handleListTradeIdeas)
	g.POST("/trade-ideas", s.handleCreateTradeIdea)
	g.PATCH("/trade-ideas/:id", s.handlePatchTradeIdea)
	g.DELETE("/trade-ideas/:id", s.handleDeleteTradeIdea)
}

func cleanIdeaText(v string, max int) string {
	v = strings.TrimSpace(v)
	if len(v) > max {
		v = v[:max]
	}
	return strings.TrimSpace(v)
}

func normalizeIdeaStatus(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "pending":
		return "pending"
	case "entered", "missed", "invalid":
		return strings.ToLower(strings.TrimSpace(v))
	default:
		return ""
	}
}

func normalizeIdeaDirection(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "unknown", "?":
		return "unknown"
	case "long", "short", "buy", "sell":
		if strings.ToLower(strings.TrimSpace(v)) == "buy" {
			return "long"
		}
		if strings.ToLower(strings.TrimSpace(v)) == "sell" {
			return "short"
		}
		return strings.ToLower(strings.TrimSpace(v))
	default:
		return ""
	}
}

func ideaNull(p *string) any {
	if p == nil || strings.TrimSpace(*p) == "" {
		return nil
	}
	return strings.TrimSpace(*p)
}

func ideaDeref(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func (s *Server) handleListTradeIdeas(c *echo.Context) error {
	if s.deps.DB == nil {
		return contentDBUnavailable()
	}
	uid := auth.UserID(c)
	status := normalizeIdeaStatus(c.QueryParam("status"))
	args := []any{uid}
	query := `
		SELECT id, account_id, setup_id, source_note_id, converted_trade_id, title, description, body,
			symbol, market, direction, timeframe, session, status, planned_for, created_at, updated_at
		FROM trade_ideas
		WHERE user_id = ?
	`
	if status != "" {
		query += ` AND status = ?`
		args = append(args, status)
	}
	query += ` ORDER BY created_at DESC LIMIT 300`
	rows, err := s.deps.DB.QueryContext(c.Request().Context(), s.contentSQL(query), args...)
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not list pre-trade ideas", nil)
	}
	defer rows.Close()
	out := []tradeIdeaDTO{}
	for rows.Next() {
		dto, err := scanTradeIdea(rows)
		if err != nil {
			return Fail(http.StatusInternalServerError, "internal", "could not read pre-trade idea", nil)
		}
		out = append(out, dto)
	}
	return c.JSON(http.StatusOK, out)
}

func (s *Server) handleCreateTradeIdea(c *echo.Context) error {
	var in tradeIdeaBody
	if err := c.Bind(&in); err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "invalid body", nil)
	}
	dto, err := s.insertTradeIdea(c, auth.UserID(c), uuid.New().String(), normalizeTradeIdeaBody(in, nil))
	if err != nil {
		return tradeIdeaErr(err)
	}
	return c.JSON(http.StatusCreated, dto)
}

func (s *Server) handlePatchTradeIdea(c *echo.Context) error {
	uid := auth.UserID(c)
	existing, err := s.getTradeIdea(c, uid, c.Param("id"))
	if errors.Is(err, sql.ErrNoRows) {
		return Fail(http.StatusNotFound, "not_found", "pre-trade idea not found", nil)
	}
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load pre-trade idea", nil)
	}
	var in tradeIdeaBody
	if err := c.Bind(&in); err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "invalid body", nil)
	}
	dto, err := s.updateTradeIdea(c, uid, existing.ID, normalizeTradeIdeaBody(in, &existing))
	if err != nil {
		return tradeIdeaErr(err)
	}
	return c.JSON(http.StatusOK, dto)
}

func (s *Server) handleDeleteTradeIdea(c *echo.Context) error {
	res, err := s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(`
		DELETE FROM trade_ideas WHERE id = ? AND user_id = ?
	`), c.Param("id"), auth.UserID(c))
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not delete pre-trade idea", nil)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Fail(http.StatusNotFound, "not_found", "pre-trade idea not found", nil)
	}
	return c.NoContent(http.StatusNoContent)
}

var errInvalidTradeIdea = errors.New("invalid pre-trade idea")

func tradeIdeaErr(err error) error {
	if errors.Is(err, errInvalidTradeIdea) {
		return Fail(http.StatusBadRequest, "bad_request", err.Error(), nil)
	}
	return Fail(http.StatusInternalServerError, "internal", "could not save pre-trade idea", nil)
}

func normalizeTradeIdeaBody(in tradeIdeaBody, existing *tradeIdeaDTO) tradeIdeaBody {
	text := func(p *string, fallback string, max int) *string {
		if p != nil {
			v := cleanIdeaText(*p, max)
			return &v
		}
		if existing != nil {
			v := fallback
			return &v
		}
		return nil
	}
	return tradeIdeaBody{
		AccountID:        text(in.AccountID, existingIdea(existing, "account"), 80),
		SetupID:          text(in.SetupID, existingIdea(existing, "setup"), 80),
		SourceNoteID:     text(in.SourceNoteID, existingIdea(existing, "source"), 80),
		ConvertedTradeID: text(in.ConvertedTradeID, existingIdea(existing, "trade"), 80),
		Title:            text(in.Title, existingIdea(existing, "title"), 160),
		Description:      text(in.Description, existingIdea(existing, "description"), 1000),
		Body:             text(in.Body, existingIdea(existing, "body"), 12000),
		Symbol:           text(in.Symbol, existingIdea(existing, "symbol"), 40),
		Market:           text(in.Market, existingIdea(existing, "market"), 40),
		Direction:        text(in.Direction, existingIdea(existing, "direction"), 20),
		Timeframe:        text(in.Timeframe, existingIdea(existing, "timeframe"), 40),
		Session:          text(in.Session, existingIdea(existing, "session"), 40),
		Status:           text(in.Status, existingIdea(existing, "status"), 20),
		PlannedFor:       text(in.PlannedFor, existingIdea(existing, "planned"), 40),
	}
}

func existingIdea(existing *tradeIdeaDTO, field string) string {
	if existing == nil {
		return ""
	}
	switch field {
	case "account":
		return existing.AccountID
	case "setup":
		return existing.SetupID
	case "source":
		return existing.SourceNoteID
	case "trade":
		return existing.ConvertedTradeID
	case "title":
		return existing.Title
	case "description":
		return existing.Description
	case "body":
		return existing.Body
	case "symbol":
		return existing.Symbol
	case "market":
		return existing.Market
	case "direction":
		return existing.Direction
	case "timeframe":
		return existing.Timeframe
	case "session":
		return existing.Session
	case "status":
		return existing.Status
	case "planned":
		return existing.PlannedFor
	default:
		return ""
	}
}

func validateTradeIdea(in tradeIdeaBody) error {
	if ideaDeref(in.Symbol) == "" {
		return errors.Join(errInvalidTradeIdea, errors.New("symbol is required"))
	}
	if normalizeIdeaStatus(ideaDeref(in.Status)) == "" {
		return errors.Join(errInvalidTradeIdea, errors.New("status must be pending, entered, missed, or invalid"))
	}
	if normalizeIdeaDirection(ideaDeref(in.Direction)) == "" {
		return errors.Join(errInvalidTradeIdea, errors.New("direction must be long, short, or unknown"))
	}
	return nil
}

func (s *Server) insertTradeIdea(c *echo.Context, userID, id string, in tradeIdeaBody) (tradeIdeaDTO, error) {
	if err := validateTradeIdea(in); err != nil {
		return tradeIdeaDTO{}, err
	}
	title := ideaDeref(in.Title)
	symbol := strings.ToUpper(ideaDeref(in.Symbol))
	if title == "" {
		title = symbol
	}
	_, err := s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(`
		INSERT INTO trade_ideas (
			id, user_id, account_id, setup_id, source_note_id, converted_trade_id, title, description, body,
			symbol, market, direction, timeframe, session, status, planned_for
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`), id, userID, ideaNull(in.AccountID), ideaNull(in.SetupID), ideaNull(in.SourceNoteID), ideaNull(in.ConvertedTradeID), title, ideaDeref(in.Description), ideaDeref(in.Body), symbol, strings.ToLower(ideaDeref(in.Market)), normalizeIdeaDirection(ideaDeref(in.Direction)), ideaDeref(in.Timeframe), strings.ToLower(ideaDeref(in.Session)), normalizeIdeaStatus(ideaDeref(in.Status)), ideaDeref(in.PlannedFor))
	if err != nil {
		return tradeIdeaDTO{}, err
	}
	return s.getTradeIdea(c, userID, id)
}

func (s *Server) updateTradeIdea(c *echo.Context, userID, id string, in tradeIdeaBody) (tradeIdeaDTO, error) {
	if err := validateTradeIdea(in); err != nil {
		return tradeIdeaDTO{}, err
	}
	title := ideaDeref(in.Title)
	symbol := strings.ToUpper(ideaDeref(in.Symbol))
	if title == "" {
		title = symbol
	}
	_, err := s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(`
		UPDATE trade_ideas SET
			account_id = ?, setup_id = ?, source_note_id = ?, converted_trade_id = ?, title = ?, description = ?, body = ?,
			symbol = ?, market = ?, direction = ?, timeframe = ?, session = ?, status = ?, planned_for = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND user_id = ?
	`), ideaNull(in.AccountID), ideaNull(in.SetupID), ideaNull(in.SourceNoteID), ideaNull(in.ConvertedTradeID), title, ideaDeref(in.Description), ideaDeref(in.Body), symbol, strings.ToLower(ideaDeref(in.Market)), normalizeIdeaDirection(ideaDeref(in.Direction)), ideaDeref(in.Timeframe), strings.ToLower(ideaDeref(in.Session)), normalizeIdeaStatus(ideaDeref(in.Status)), ideaDeref(in.PlannedFor), id, userID)
	if err != nil {
		return tradeIdeaDTO{}, err
	}
	return s.getTradeIdea(c, userID, id)
}

func (s *Server) getTradeIdea(c *echo.Context, userID, id string) (tradeIdeaDTO, error) {
	return scanTradeIdea(s.deps.DB.QueryRowContext(c.Request().Context(), s.contentSQL(`
		SELECT id, account_id, setup_id, source_note_id, converted_trade_id, title, description, body,
			symbol, market, direction, timeframe, session, status, planned_for, created_at, updated_at
		FROM trade_ideas
		WHERE id = ? AND user_id = ?
	`), id, userID))
}

func scanTradeIdea(scanner interface{ Scan(dest ...any) error }) (tradeIdeaDTO, error) {
	var out tradeIdeaDTO
	var accountID, setupID, sourceNoteID, tradeID sql.NullString
	err := scanner.Scan(&out.ID, &accountID, &setupID, &sourceNoteID, &tradeID, &out.Title, &out.Description, &out.Body, &out.Symbol, &out.Market, &out.Direction, &out.Timeframe, &out.Session, &out.Status, &out.PlannedFor, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return out, err
	}
	out.AccountID = accountID.String
	out.SetupID = setupID.String
	out.SourceNoteID = sourceNoteID.String
	out.ConvertedTradeID = tradeID.String
	return out, nil
}

func (s *Server) syncSessionPlanIdeas(c *echo.Context, userID string, note noteDTO) {
	if s.deps.DB == nil || note.Type != noteTypeSessionPlan {
		return
	}
	for _, row := range normalizeNoteSymbols(note.Symbols) {
		symbol := strings.ToUpper(strings.TrimSpace(row.Symbol))
		if symbol == "" {
			continue
		}
		title := symbol
		body := strings.TrimSpace(row.Body)
		_, _ = s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(`
			INSERT INTO trade_ideas (
				id, user_id, source_note_id, title, description, body, symbol, direction, status, planned_for
			) VALUES (?, ?, ?, ?, ?, ?, ?, 'unknown', 'pending', ?)
			ON CONFLICT(user_id, source_note_id, symbol) DO UPDATE SET
				body = excluded.body,
				description = excluded.description,
				planned_for = excluded.planned_for,
				updated_at = CURRENT_TIMESTAMP
		`), uuid.New().String(), userID, note.ID, title, body, body, symbol, note.OccurredAt)
	}
}
