package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tradermemos/api/internal/api"
)

func TestPlaybookAnalyticsIncludesLegacyAndMultiSetupLinks(t *testing.T) {
	s := testServer(t)
	tok := registerAndLogin(t, s, "playbook-analytics@x.com")
	acc := accountID(t, s, tok)

	orb := createSetup(t, s, tok, "ORB")
	fvg := createSetup(t, s, tok, "FVG")

	aapl := closedTradeWithPnl(t, s, tok, acc, "AAPL", 100, 10, 12) // +200
	msft := closedTradeWithPnl(t, s, tok, acc, "MSFT", 50, 20, 18)  // -100

	rec := do(s, http.MethodPatch, "/api/v1/trades/"+aapl,
		`{"setup_id":"`+orb+`","initial_risk":100,"target_price":14,"stop_price":9}`, tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(s, http.MethodPatch, "/api/v1/trades/"+msft,
		`{"setup_ids":["`+orb+`","`+fvg+`"],"initial_risk":50,"target_price":24,"stop_price":19}`, tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(s, http.MethodGet, "/api/v1/analytics/playbooks?account_id="+acc, "", tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out []struct {
		Key         string   `json:"key"`
		SetupID     string   `json:"setup_id"`
		TradeIDs    []string `json:"trade_ids"`
		MaxDrawdown float64  `json:"max_drawdown"`
		TotalR      float64  `json:"total_r"`
		AvgRR       float64  `json:"avg_risk_reward"`
		Summary     struct {
			TotalTrades  int     `json:"total_trades"`
			NetPnl       float64 `json:"net_pnl"`
			ProfitFactor float64 `json:"profit_factor"`
		} `json:"summary"`
		RSummary struct {
			TotalTrades int     `json:"total_trades"`
			AvgR        float64 `json:"avg_r"`
			Excluded    int     `json:"excluded"`
		} `json:"r_summary"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))

	got := map[string]any{}
	for _, row := range out {
		got[row.Key] = row
	}
	orbRow := got["ORB"].(struct {
		Key         string   `json:"key"`
		SetupID     string   `json:"setup_id"`
		TradeIDs    []string `json:"trade_ids"`
		MaxDrawdown float64  `json:"max_drawdown"`
		TotalR      float64  `json:"total_r"`
		AvgRR       float64  `json:"avg_risk_reward"`
		Summary     struct {
			TotalTrades  int     `json:"total_trades"`
			NetPnl       float64 `json:"net_pnl"`
			ProfitFactor float64 `json:"profit_factor"`
		} `json:"summary"`
		RSummary struct {
			TotalTrades int     `json:"total_trades"`
			AvgR        float64 `json:"avg_r"`
			Excluded    int     `json:"excluded"`
		} `json:"r_summary"`
	})
	require.Equal(t, 2, orbRow.Summary.TotalTrades)
	require.Equal(t, 100.0, orbRow.Summary.NetPnl)
	require.Equal(t, 2, orbRow.RSummary.TotalTrades)
	require.Equal(t, 0.0, orbRow.RSummary.AvgR)
	require.Equal(t, 0, orbRow.RSummary.Excluded)
	require.Equal(t, 0.0, orbRow.TotalR)
	require.Equal(t, 100.0, orbRow.MaxDrawdown)
	require.Len(t, orbRow.TradeIDs, 2)

	fvgRow := got["FVG"].(struct {
		Key         string   `json:"key"`
		SetupID     string   `json:"setup_id"`
		TradeIDs    []string `json:"trade_ids"`
		MaxDrawdown float64  `json:"max_drawdown"`
		TotalR      float64  `json:"total_r"`
		AvgRR       float64  `json:"avg_risk_reward"`
		Summary     struct {
			TotalTrades  int     `json:"total_trades"`
			NetPnl       float64 `json:"net_pnl"`
			ProfitFactor float64 `json:"profit_factor"`
		} `json:"summary"`
		RSummary struct {
			TotalTrades int     `json:"total_trades"`
			AvgR        float64 `json:"avg_r"`
			Excluded    int     `json:"excluded"`
		} `json:"r_summary"`
	})
	require.Equal(t, 1, fvgRow.Summary.TotalTrades)
	require.Equal(t, -100.0, fvgRow.Summary.NetPnl)
	require.Equal(t, -2.0, fvgRow.RSummary.AvgR)
}

func createSetup(t *testing.T, s *api.Server, token, name string) string {
	t.Helper()
	rec := do(s, http.MethodPost, "/api/v1/setups", `{"name":"`+name+`"}`, token)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var setup map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &setup))
	return setup["id"].(string)
}

func closedTradeWithPnl(t *testing.T, s *api.Server, token, acc, symbol string, qty, entry, exit float64) string {
	t.Helper()
	mk := func(side string, price float64, ts string) {
		body := fmt.Sprintf(`{"account_id":%q,"symbol":%q,"instrument_type":"stock","side":%q,"quantity":%g,"price":%g,"executed_at":%q}`,
			acc, symbol, side, qty, price, ts)
		require.Equal(t, http.StatusCreated, do(s, http.MethodPost, "/api/v1/executions", body, token).Code)
	}
	mk("buy", entry, "2026-01-01T10:00:00Z")
	mk("sell", exit, "2026-01-01T11:00:00Z")

	rec := do(s, http.MethodGet, "/api/v1/trades?account_id="+acc, "", token)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var trades []struct {
		ID     string `json:"id"`
		Symbol string `json:"symbol"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &trades))
	for _, tr := range trades {
		if tr.Symbol == symbol {
			return tr.ID
		}
	}
	t.Fatalf("closed trade for %s not found", symbol)
	return ""
}
