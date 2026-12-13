package marketdata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// cryptoProvider serves exchange pairs such as SOLUSDT from Binance's public
// market-data host (no key, no account) and everything else from the fallback.
type cryptoProvider struct {
	fallback Provider
	base     string
	client   *http.Client
}

// WithCryptoPairs adds exact exchange prices for USDT/USDC crypto pairs.
func WithCryptoPairs(fallback Provider) Provider {
	return &cryptoProvider{fallback: fallback, base: "https://data-api.binance.vision", client: &http.Client{Timeout: 15 * time.Second}}
}

func (p *cryptoProvider) Name() string { return p.fallback.Name() }

func exchangePair(symbol string) string {
	s := strings.NewReplacer("/", "", "-", "", "_", "", " ", "").Replace(strings.ToUpper(symbol))
	for _, quote := range []string{"USDT", "USDC"} {
		if len(s) > len(quote) && strings.HasSuffix(s, quote) {
			return s
		}
	}
	return ""
}

var binanceIntervals = map[string]string{"1": "1m", "5": "5m", "15": "15m", "30": "30m", "60": "1h", "240": "4h", "D": "1d", "W": "1w", "M": "1M"}

func (p *cryptoProvider) FetchBars(ctx context.Context, req Request) ([]Bar, error) {
	pair := exchangePair(req.Symbol)
	interval := binanceIntervals[req.Interval]
	if pair == "" || interval == "" {
		return p.fallback.FetchBars(ctx, req)
	}
	q := url.Values{}
	q.Set("symbol", pair)
	q.Set("interval", interval)
	q.Set("endTime", strconv.FormatInt(req.To.UnixMilli(), 10))
	q.Set("limit", "1000")
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, p.base+"/api/v3/klines?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusBadRequest { // unknown pair
		return []Bar{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance klines: %s", resp.Status)
	}
	var rows [][]any
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rows); err != nil {
		return nil, err
	}
	number := func(v any) float64 {
		s, _ := v.(string)
		f, _ := strconv.ParseFloat(s, 64)
		return f
	}
	bars := make([]Bar, 0, len(rows))
	for _, r := range rows {
		if len(r) < 6 {
			continue
		}
		ms, _ := r[0].(float64)
		if int64(ms) < req.From.UnixMilli() {
			continue
		}
		bars = append(bars, Bar{Time: int64(ms) / 1000, Open: number(r[1]), High: number(r[2]), Low: number(r[3]), Close: number(r[4]), Volume: number(r[5])})
	}
	return bars, nil
}
