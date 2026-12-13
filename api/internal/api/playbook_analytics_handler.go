package api

import (
	"context"
	"math"
	"net/http"
	"sort"

	"github.com/labstack/echo/v5"
	"github.com/tradermemos/api/internal/analytics"
	"github.com/tradermemos/api/internal/auth"
	"github.com/tradermemos/api/internal/money"
	"github.com/tradermemos/api/internal/store"
)

type playbookAnalyticsRow struct {
	Key              string             `json:"key"`
	SetupID          string             `json:"setup_id"`
	Summary          analytics.Summary  `json:"summary"`
	RSummary         analytics.RSummary `json:"r_summary"`
	MaxDrawdown      float64            `json:"max_drawdown"`
	TotalR           float64            `json:"total_r"`
	AvgRiskReward    float64            `json:"avg_risk_reward"`
	PerformanceScore float64            `json:"performance_score"`
	SampleLabel      string             `json:"sample_label"`
	BestTrade        *playbookTradeRef  `json:"best_trade,omitempty"`
	WorstTrade       *playbookTradeRef  `json:"worst_trade,omitempty"`
	TradeIDs         []string           `json:"trade_ids"`
}

type playbookTradeRef struct {
	ID        string  `json:"id"`
	Symbol    string  `json:"symbol"`
	NetPnl    float64 `json:"net_pnl"`
	RMultiple float64 `json:"r_multiple,omitempty"`
	ClosedAt  string  `json:"closed_at"`
}

type playbookMetricTrade struct {
	trade       store.Trade
	closed      analytics.ClosedTrade
	initialRisk float64
	hasRisk     bool
	target      float64
	hasTarget   bool
	stop        float64
	hasStop     bool
}

func (s *Server) handlePlaybookAnalytics(c *echo.Context) error {
	ctx := c.Request().Context()
	uid := auth.UserID(c)
	f, err := parseFilters(c)
	if err != nil {
		return Fail(http.StatusBadRequest, "bad_request", err.Error(), nil)
	}
	rows, err := s.loadClosedTrades(ctx, uid, f)
	if err != nil {
		return failLoad(err, "could not compute playbook analytics")
	}
	setups, err := s.deps.Store.ListSetups(ctx, uid)
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load setups", nil)
	}
	risks, err := s.deps.Store.ListJournalRisks(ctx, uid)
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load risk", nil)
	}
	riskByTrade := make(map[string]float64, len(risks))
	for _, r := range risks {
		if r.InitialRisk.Valid && r.InitialRisk.Float64 > 0 {
			riskByTrade[r.TradeID] = r.InitialRisk.Float64
		}
	}
	journals, err := s.deps.Store.ListTradeJournalsForUser(ctx, uid)
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load trade journals", nil)
	}
	journalByTrade := make(map[string]store.TradeJournal, len(journals))
	for _, j := range journals {
		journalByTrade[j.TradeID] = j
	}

	links, err := s.playbookSetupLinks(ctx, uid)
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load setup links", nil)
	}
	legacy, err := s.playbookLegacySetupLinks(ctx, uid)
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load legacy setup links", nil)
	}
	for tradeID, setupID := range legacy {
		if len(links[tradeID]) == 0 && setupID != "" {
			links[tradeID] = []string{setupID}
		}
	}

	groups := map[string][]playbookMetricTrade{}
	for _, t := range rows {
		if !t.NetPnl.Valid || !t.ClosedAt.Valid {
			continue
		}
		ct := analytics.ClosedTrade{
			NetPnl:    t.NetPnl.Float64,
			GrossPnl:  grossPnlOf(t),
			FeesTotal: t.FeesTotal,
			OpenedAt:  t.OpenedAt,
			ClosedAt:  t.ClosedAt.Time,
		}
		risk, hasRisk := riskByTrade[t.ID]
		mt := playbookMetricTrade{trade: t, closed: ct, initialRisk: risk, hasRisk: hasRisk}
		if j, ok := journalByTrade[t.ID]; ok {
			if j.TargetPrice.Valid {
				mt.target, mt.hasTarget = j.TargetPrice.Float64, true
			}
			if j.StopPrice.Valid {
				mt.stop, mt.hasStop = j.StopPrice.Float64, true
			}
		}
		ids := links[t.ID]
		if len(ids) == 0 {
			groups[""] = append(groups[""], mt)
			continue
		}
		seen := map[string]bool{}
		for _, id := range ids {
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			groups[id] = append(groups[id], mt)
		}
	}

	out := make([]playbookAnalyticsRow, 0, len(setups)+1)
	for _, setup := range setups {
		out = append(out, summarizePlaybookGroup(setup.ID, setup.Name, groups[setup.ID]))
	}
	if none := groups[""]; len(none) > 0 {
		out = append(out, summarizePlaybookGroup("", "(none)", none))
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].PerformanceScore != out[j].PerformanceScore {
			return out[i].PerformanceScore > out[j].PerformanceScore
		}
		if out[i].Summary.NetPnl != out[j].Summary.NetPnl {
			return out[i].Summary.NetPnl > out[j].Summary.NetPnl
		}
		return out[i].Key < out[j].Key
	})
	return c.JSON(http.StatusOK, out)
}

func (s *Server) playbookSetupLinks(ctx context.Context, userID string) (map[string][]string, error) {
	rows, err := s.deps.DB.QueryContext(ctx, s.contentSQL(`
		SELECT ts.trade_id, ts.setup_id
		FROM trade_setups ts
		JOIN setups s ON s.id = ts.setup_id
		WHERE s.user_id = ?
	`), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var tradeID, setupID string
		if err := rows.Scan(&tradeID, &setupID); err != nil {
			return nil, err
		}
		out[tradeID] = append(out[tradeID], setupID)
	}
	return out, rows.Err()
}

func (s *Server) playbookLegacySetupLinks(ctx context.Context, userID string) (map[string]string, error) {
	rows, err := s.deps.DB.QueryContext(ctx, s.contentSQL(`
		SELECT tj.trade_id, tj.setup_id
		FROM trade_journal tj
		JOIN setups s ON s.id = tj.setup_id
		WHERE tj.user_id = ? AND tj.setup_id IS NOT NULL AND tj.setup_id <> ''
	`), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var tradeID, setupID string
		if err := rows.Scan(&tradeID, &setupID); err != nil {
			return nil, err
		}
		out[tradeID] = setupID
	}
	return out, rows.Err()
}

func summarizePlaybookGroup(setupID, name string, trades []playbookMetricTrade) playbookAnalyticsRow {
	closed := make([]analytics.ClosedTrade, 0, len(trades))
	riskTrades := make([]analytics.RiskTrade, 0, len(trades))
	ids := make([]string, 0, len(trades))
	excludedRisk := 0
	totalR := 0.0
	rrSum := 0.0
	rrCount := 0
	var best, worst *playbookTradeRef

	sort.SliceStable(trades, func(i, j int) bool {
		return trades[i].closed.ClosedAt.Before(trades[j].closed.ClosedAt)
	})

	for _, t := range trades {
		closed = append(closed, t.closed)
		ids = append(ids, t.trade.ID)
		var rMultiple float64
		if t.hasRisk && t.initialRisk > 0 {
			rMultiple = money.Round2(t.trade.NetPnl.Float64 / t.initialRisk)
			totalR += rMultiple
			riskTrades = append(riskTrades, analytics.RiskTrade{
				NetPnl:      t.trade.NetPnl.Float64,
				InitialRisk: t.initialRisk,
				FeesTotal:   t.trade.FeesTotal,
			})
		} else if t.trade.RMultiple.Valid {
			rMultiple = t.trade.RMultiple.Float64
			totalR += rMultiple
		} else {
			excludedRisk++
		}
		if rr, ok := plannedRiskReward(t); ok {
			rrSum += rr
			rrCount++
		}
		ref := &playbookTradeRef{
			ID:        t.trade.ID,
			Symbol:    t.trade.Symbol,
			NetPnl:    money.Round2(t.trade.NetPnl.Float64),
			RMultiple: rMultiple,
			ClosedAt:  t.closed.ClosedAt.Format(timeFormatRFC3339),
		}
		if best == nil || ref.NetPnl > best.NetPnl {
			best = ref
		}
		if worst == nil || ref.NetPnl < worst.NetPnl {
			worst = ref
		}
	}

	summary := analytics.Summarize(closed)
	rSummary := analytics.SummarizeR(riskTrades, excludedRisk)
	row := playbookAnalyticsRow{
		Key:         name,
		SetupID:     setupID,
		Summary:     summary,
		RSummary:    rSummary,
		MaxDrawdown: analytics.EquityCurve(0, nil, closed).MaxDrawdown,
		TotalR:      money.Round2(totalR),
		SampleLabel: playbookSampleLabel(summary.TotalTrades),
		BestTrade:   best,
		WorstTrade:  worst,
		TradeIDs:    ids,
	}
	if rrCount > 0 {
		row.AvgRiskReward = money.Round2(rrSum / float64(rrCount))
	}
	row.PerformanceScore = playbookPerformanceScore(row)
	return row
}

const timeFormatRFC3339 = "2006-01-02T15:04:05Z07:00"

func plannedRiskReward(t playbookMetricTrade) (float64, bool) {
	if !t.hasTarget || !t.hasStop {
		return 0, false
	}
	entry := t.trade.AvgEntryPrice
	risk := math.Abs(entry - t.stop)
	reward := math.Abs(t.target - entry)
	if risk <= 0 || reward <= 0 {
		return 0, false
	}
	return money.Round2(reward / risk), true
}

func playbookSampleLabel(trades int) string {
	if trades >= 30 {
		return "Reliable sample"
	}
	if trades >= 10 {
		return "Building sample"
	}
	if trades > 0 {
		return "Small sample"
	}
	return "No trades"
}

func playbookPerformanceScore(row playbookAnalyticsRow) float64 {
	if row.Summary.TotalTrades == 0 {
		return 0
	}
	sample := math.Min(float64(row.Summary.TotalTrades)/20, 1)
	pf := math.Min(row.Summary.ProfitFactor, 5) / 5
	expectancy := math.Tanh(row.Summary.Expectancy / 100)
	avgR := math.Tanh(row.RSummary.AvgR)
	drawdownPenalty := 0.0
	if row.MaxDrawdown > 0 && row.Summary.GrossProfit > 0 {
		drawdownPenalty = math.Min(row.MaxDrawdown/row.Summary.GrossProfit, 1)
	}
	score := sample * (row.Summary.WinRate*0.2 + pf*0.25 + expectancy*0.25 + avgR*0.3)
	score -= drawdownPenalty * 0.15
	return money.Round2(score * 100)
}
