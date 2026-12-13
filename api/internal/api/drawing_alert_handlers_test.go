package api_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tradermemos/api/internal/api"
	"github.com/tradermemos/api/internal/auth"
	"github.com/tradermemos/api/internal/db"
	"github.com/tradermemos/api/internal/drawalerts"
	"github.com/tradermemos/api/internal/marketdata"
	"github.com/tradermemos/api/internal/store"
)

type fixedPrices struct{ price float64 }

func (f *fixedPrices) Name() string { return "fixed" }

func (f *fixedPrices) FetchBars(_ context.Context, req marketdata.Request) ([]marketdata.Bar, error) {
	at := req.To.Unix() / 60 * 60
	return []marketdata.Bar{{Time: at, Open: f.price, High: f.price, Low: f.price, Close: f.price}}, nil
}

func TestDrawingAlertFiresOnceAndIsPrivate(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	require.NoError(t, db.Migrate(conn))
	q := store.NewForDriver(conn, "sqlite")
	j := auth.NewJWT("test")
	prices := &fixedPrices{price: 90}
	watcher := &drawalerts.Service{
		Store: drawalerts.Store{DB: conn}, Users: q, Provider: prices, Log: slog.Default(),
	}
	s := api.New(api.Deps{
		JWT: j, Auth: auth.NewService(q, j, true), DB: conn, Driver: db.DriverSQLite, Store: q,
		DrawingAlerts: watcher,
	})
	owner := registerAndLogin(t, s, "owner@example.com")

	body := `{"symbol":"solusdt","definition":{"instrument_type":"crypto","interval":"D",
		"line":{"id":"l1","type":"horizontal","price":100},"condition":"crossing","trigger":"once",
		"expires_at":0,"name":"","message":"{{ticker}} crossed {{price}}","notify":{"toast":true}}}`
	rec := call(s, http.MethodPost, "/api/v1/drawing-alerts", body, owner)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))

	take := func() string {
		rec := call(s, http.MethodPost, "/api/v1/drawing-alerts/events/take", "", owner)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		return rec.Body.String()
	}
	require.NoError(t, watcher.Run(t.Context()))
	require.JSONEq(t, `[]`, take(), "price has not reached the line")

	prices.price = 110
	watcher.Now = func() time.Time { return time.Now().Add(time.Minute) }
	require.NoError(t, watcher.Run(t.Context()))
	require.Contains(t, take(), "SOLUSDT crossed 100.00")
	require.JSONEq(t, `[]`, take(), "shown once")

	list := call(s, http.MethodGet, "/api/v1/drawing-alerts?symbol=SOLUSDT", "", owner)
	require.Contains(t, list.Body.String(), `"status":"triggered"`)

	other := registerAndLogin(t, s, "other@example.com")
	require.JSONEq(t, `[]`, call(s, http.MethodGet, "/api/v1/drawing-alerts", "", other).Body.String())
	require.Equal(t, http.StatusNotFound, call(s, http.MethodDelete, "/api/v1/drawing-alerts/"+created.ID, "", other).Code)
	require.Equal(t, http.StatusNoContent, call(s, http.MethodDelete, "/api/v1/drawing-alerts/"+created.ID, "", owner).Code)

	bad := `{"symbol":"X","definition":{"interval":"D","line":{"type":"rectangle"},"condition":"crossing","trigger":"once"}}`
	require.Equal(t, http.StatusBadRequest, call(s, http.MethodPost, "/api/v1/drawing-alerts", bad, owner).Code)
}
