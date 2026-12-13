package api

import (
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/labstack/echo/v5"
	"github.com/tradermemos/api/internal/auth"
	"github.com/tradermemos/api/internal/db"
	"github.com/tradermemos/api/internal/drawalerts"
)

const maxDrawingAlertsPerUser = 100

func (s *Server) drawingAlertRoutes(g *echo.Group) {
	g.GET("/drawing-alerts", s.handleListDrawingAlerts)
	g.POST("/drawing-alerts", s.handleCreateDrawingAlert)
	g.DELETE("/drawing-alerts/:id", s.handleDeleteDrawingAlert)
	g.POST("/drawing-alerts/events/take", s.handleTakeDrawingAlertEvents)
}

func (s *Server) drawingAlertStore() drawalerts.Store {
	return drawalerts.Store{DB: s.deps.DB, Postgres: s.deps.Driver == db.DriverPostgres}
}

func (s *Server) handleListDrawingAlerts(c *echo.Context) error {
	out, err := s.drawingAlertStore().ForUser(c.Request().Context(), auth.UserID(c),
		strings.ToUpper(strings.TrimSpace(c.QueryParam("symbol"))))
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load alerts", nil)
	}
	return c.JSON(http.StatusOK, out)
}

func (s *Server) handleCreateDrawingAlert(c *echo.Context) error {
	var in struct {
		Symbol     string                `json:"symbol"`
		Definition drawalerts.Definition `json:"definition"`
	}
	if err := c.Bind(&in); err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "invalid body", nil)
	}
	symbol := strings.ToUpper(strings.TrimSpace(in.Symbol))
	if symbol == "" || len(symbol) > 32 {
		return Fail(http.StatusBadRequest, "bad_request", "symbol is required", nil)
	}
	if err := in.Definition.Validate(); err != nil {
		return Fail(http.StatusBadRequest, "bad_request", err.Error(), nil)
	}
	ctx, uid, alerts := c.Request().Context(), auth.UserID(c), s.drawingAlertStore()
	existing, err := alerts.ForUser(ctx, uid, "")
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load alerts", nil)
	}
	if len(existing) >= maxDrawingAlertsPerUser {
		return Fail(http.StatusBadRequest, "bad_request", "alert limit reached; delete one first", nil)
	}
	now := time.Now().Unix()
	alert := drawalerts.Alert{
		ID: uuid.New().String(), UserID: uid, Symbol: symbol, Status: drawalerts.StatusActive,
		Definition: in.Definition, CreatedAt: now,
		State: drawalerts.State{CheckedAt: now},
	}
	// Which side of the line price is on now, so the first cross is not missed.
	if s.deps.DrawingAlerts != nil {
		if price, ok := s.deps.DrawingAlerts.Price(ctx, symbol, in.Definition.InstrumentType); ok {
			alert.State.LastPrice = &price
		}
	}
	if err := alerts.Insert(ctx, alert); err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not save the alert", nil)
	}
	return c.JSON(http.StatusCreated, alert)
}

func (s *Server) handleDeleteDrawingAlert(c *echo.Context) error {
	found, err := s.drawingAlertStore().Delete(c.Request().Context(), auth.UserID(c), c.Param("id"))
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not delete the alert", nil)
	}
	if !found {
		return Fail(http.StatusNotFound, "not_found", "alert not found", nil)
	}
	return c.NoContent(http.StatusNoContent)
}

func (s *Server) handleTakeDrawingAlertEvents(c *echo.Context) error {
	out, err := s.drawingAlertStore().TakeEvents(c.Request().Context(), auth.UserID(c))
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load alert events", nil)
	}
	return c.JSON(http.StatusOK, out)
}
