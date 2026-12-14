package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTradingViewWebhookSavesFills(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "owner@example.com")

	do := func(method, path, token, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		s.Echo.ServeHTTP(rec, req)
		return rec
	}

	rec := do(http.MethodPost, "/api/v1/accounts", owner, `{"name":"TV","base_currency":"USD"}`)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var account struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &account))

	create := `{"account_id":"` + account.ID + `"}`
	other := registerAndLogin(t, s, "other@example.com")
	require.Equal(t, http.StatusNotFound, do(http.MethodPost, "/api/v1/trade-webhooks", other, create).Code)

	rec = do(http.MethodPost, "/api/v1/trade-webhooks", owner, create)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var hook struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &hook))

	buy := `{"symbol":"BINANCE:SOLUSDT","side":"buy","quantity":"10","price":100,"time":"2026-12-01T10:00:00Z"}`
	rec = do(http.MethodPost, hook.Path, "", buy)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"inserted":1,"skipped":0}`, rec.Body.String())
	// TradingView may deliver the same message again.
	require.JSONEq(t, `{"inserted":0,"skipped":1}`, do(http.MethodPost, hook.Path, "", buy).Body.String())

	for _, bad := range []string{
		`not json`,
		`{"symbol":"SOLUSDT","side":"{{strategy.order.action}}","quantity":"1","price":"1"}`,
		`{"symbol":"SOLUSDT","side":"buy","quantity":"0","price":"1"}`,
		`{"symbol":"SOLUSDT","side":"buy","quantity":"1","price":"NaN"}`,
	} {
		require.Equal(t, http.StatusBadRequest, do(http.MethodPost, hook.Path, "", bad).Code, bad)
	}

	sell := `{"symbol":"SOLUSDT","side":"sell","quantity":"10","price":"120","time":"2026-12-02T10:00:00Z"}`
	require.Equal(t, http.StatusOK, do(http.MethodPost, hook.Path, "", sell).Code)

	trades := do(http.MethodGet, "/api/v1/trades?account_id="+account.ID, owner, "").Body.String()
	require.Contains(t, trades, `"SOLUSDT"`)
	require.NotContains(t, trades, "BINANCE")
	require.Contains(t, trades, "200")
	require.Contains(t, trades, `"crypto"`)

	list := do(http.MethodGet, "/api/v1/trade-webhooks", owner, "").Body.String()
	require.Contains(t, list, "SELL 10 SOLUSDT at 120")
	require.NotContains(t, list, `"path"`)
	require.Equal(t, "[]\n", do(http.MethodGet, "/api/v1/trade-webhooks", other, "").Body.String())
	require.Equal(t, http.StatusNotFound, do(http.MethodDelete, "/api/v1/trade-webhooks/"+hook.ID, other, "").Code)

	// Making a new one revokes the old URL, and so does deleting it.
	rec = do(http.MethodPost, "/api/v1/trade-webhooks", owner, create)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.Equal(t, http.StatusNotFound, do(http.MethodPost, hook.Path, "", buy).Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &hook))
	require.Equal(t, http.StatusNoContent, do(http.MethodDelete, "/api/v1/trade-webhooks/"+hook.ID, owner, "").Code)
	require.Equal(t, http.StatusNotFound, do(http.MethodPost, hook.Path, "", buy).Code)
}

func TestImportPreviewRecognisesTradingViewOrderHistory(t *testing.T) {
	s := testServer(t)
	token := registerAndLogin(t, s, "tv@example.com")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/accounts", strings.NewReader(`{"name":"TV","base_currency":"USD"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.Echo.ServeHTTP(rec, req)
	var account struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &account))

	csv := "Symbol,Side,Type,Qty,Limit Price,Stop Price,Fill Price,Status,Commission,Placing Time,Closing Time,Order ID\n" +
		"BINANCE:SOLUSDT,Buy,Market,10,,,100,Filled,1,2026-12-01 09:00:00,2026-12-01 10:00:00,1\n" +
		"BINANCE:SOLUSDT,Sell,Limit,10,130,,,Cancelled,,2026-12-01 11:00:00,2026-12-01 12:00:00,2\n" +
		"BINANCE:SOLUSDT,Sell,Market,10,,,120,Filled,1,2026-12-02 09:00:00,2026-12-02 10:00:00,3\n"
	fields := map[string]string{"account_id": account.ID}

	rec = httptest.NewRecorder()
	s.Echo.ServeHTTP(rec, multipartReq(t, "/api/v1/imports", token, csv, fields))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var preview struct {
		Broker  string            `json:"detected_broker"`
		Mapping map[string]string `json:"suggested_mapping"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &preview))
	require.Equal(t, "TradingView (Order history)", preview.Broker)
	require.Equal(t, "Fill Price", preview.Mapping["price"])
	require.Equal(t, "Closing Time", preview.Mapping["executed_at"])
	require.Empty(t, preview.Mapping["close_time"])

	mapping, err := json.Marshal(preview.Mapping)
	require.NoError(t, err)
	fields["column_mapping"] = string(mapping)
	rec = httptest.NewRecorder()
	s.Echo.ServeHTTP(rec, multipartReq(t, "/api/v1/imports/commit", token, csv, fields))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"inserted":2`)
	require.Contains(t, rec.Body.String(), `"errors":[]`)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/trades?account_id="+account.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	s.Echo.ServeHTTP(rec, req)
	require.Contains(t, rec.Body.String(), `"SOLUSDT"`)
	require.NotContains(t, rec.Body.String(), "BINANCE")
	require.Contains(t, rec.Body.String(), `"crypto"`)
}
