package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tradermemos/api/internal/api"
)

func TestAISignalPerformanceSummarizesLinkedTrades(t *testing.T) {
	s := testServer(t)
	tok := registerAndLogin(t, s, "ai-signals-owner@example.com")
	acc := accountID(t, s, tok)

	winTrade := closedStockTradeID(t, s, tok, acc, "AAPL", 10, 12)
	lossTrade := closedStockTradeID(t, s, tok, acc, "MSFT", 20, 18)

	winSignal := createAISignal(t, s, tok, `{"symbol":"AAPL","market":"stocks","direction":"long","timeframe":"1h","status":"active","confidence_label":"high","confidence_score":80}`)
	lossSignal := createAISignal(t, s, tok, `{"symbol":"MSFT","market":"stocks","direction":"long","timeframe":"1h","status":"active","confidence_label":"low","confidence_score":35}`)
	_ = createAISignal(t, s, tok, `{"symbol":"EURUSD","market":"forex","direction":"short","timeframe":"4h","status":"missed","confidence_label":"medium","confidence_score":55}`)

	rec := do(s, http.MethodPatch, "/api/v1/ai-signals/"+winSignal, `{"converted_trade_id":"`+winTrade+`","status":"converted"}`, tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	rec = do(s, http.MethodPatch, "/api/v1/ai-signals/"+lossSignal, `{"converted_trade_id":"`+lossTrade+`","status":"converted"}`, tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(s, http.MethodGet, "/api/v1/ai-signals/performance", "", tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out struct {
		TotalSignals       int64    `json:"total_signals"`
		ConvertedSignals   int64    `json:"converted_signals"`
		LinkedClosedTrades int64    `json:"linked_closed_trades"`
		MissedSignals      int64    `json:"missed_signals"`
		ConversionRate     *float64 `json:"conversion_rate"`
		WinRate            *float64 `json:"win_rate"`
		TotalPnl           float64  `json:"total_pnl"`
		BestTrade          struct {
			Symbol string  `json:"symbol"`
			Pnl    float64 `json:"pnl"`
		} `json:"best_trade"`
		WorstTrade struct {
			Symbol string  `json:"symbol"`
			Pnl    float64 `json:"pnl"`
		} `json:"worst_trade"`
		ByMarket []struct {
			Key      string   `json:"key"`
			Signals  int64    `json:"signals"`
			Trades   int64    `json:"trades"`
			WinRate  *float64 `json:"win_rate"`
			TotalPnl float64  `json:"total_pnl"`
		} `json:"by_market"`
		ConfidenceCalibration []struct {
			Label      string   `json:"label"`
			Trades     int64    `json:"trades"`
			AveragePnl *float64 `json:"average_pnl"`
		} `json:"confidence_calibration"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.EqualValues(t, 3, out.TotalSignals)
	require.EqualValues(t, 2, out.ConvertedSignals)
	require.EqualValues(t, 2, out.LinkedClosedTrades)
	require.EqualValues(t, 1, out.MissedSignals)
	require.InDelta(t, 66.666, *out.ConversionRate, 0.01)
	require.InDelta(t, 50, *out.WinRate, 0.01)
	require.InDelta(t, 0, out.TotalPnl, 0.001)
	require.Equal(t, "AAPL", out.BestTrade.Symbol)
	require.InDelta(t, 20, out.BestTrade.Pnl, 0.001)
	require.Equal(t, "MSFT", out.WorstTrade.Symbol)
	require.InDelta(t, -20, out.WorstTrade.Pnl, 0.001)
	require.NotEmpty(t, out.ByMarket)
	require.Equal(t, "stocks", out.ByMarket[0].Key)
	require.EqualValues(t, 2, out.ByMarket[0].Trades)
	require.InDelta(t, 50, *out.ByMarket[0].WinRate, 0.01)
	require.NotEmpty(t, out.ConfidenceCalibration)
}

func createAISignal(t *testing.T, s *api.Server, token, body string) string {
	t.Helper()
	rec := do(s, http.MethodPost, "/api/v1/ai-signals", body, token)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var out struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.NotEmpty(t, out.ID)
	return out.ID
}

func closedStockTradeID(t *testing.T, s *api.Server, token, acc, symbol string, entry, exit float64) string {
	t.Helper()
	buy := fmt.Sprintf(`{"account_id":%q,"symbol":%q,"instrument_type":"stock","side":"buy","quantity":10,"price":%g,"executed_at":"2026-01-01T10:00:00Z"}`, acc, symbol, entry)
	sell := fmt.Sprintf(`{"account_id":%q,"symbol":%q,"instrument_type":"stock","side":"sell","quantity":10,"price":%g,"executed_at":"2026-01-01T11:00:00Z"}`, acc, symbol, exit)
	require.Equal(t, http.StatusCreated, do(s, http.MethodPost, "/api/v1/executions", buy, token).Code)
	require.Equal(t, http.StatusCreated, do(s, http.MethodPost, "/api/v1/executions", sell, token).Code)
	rec := do(s, http.MethodGet, "/api/v1/trades?account_id="+acc, "", token)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var trades []struct {
		ID     string `json:"id"`
		Symbol string `json:"symbol"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &trades))
	for _, trade := range trades {
		if trade.Symbol == symbol {
			return trade.ID
		}
	}
	t.Fatalf("trade for %s not found", symbol)
	return ""
}
