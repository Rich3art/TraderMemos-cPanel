package jobs

import (
	"strings"
	"testing"
	"time"

	"github.com/tradermemos/api/internal/analytics"
	"github.com/tradermemos/api/internal/store"
)

func TestDueAnalyticsEmailPeriodsHonorsTimezoneAndDedupes(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Dubai")
	if err != nil {
		t.Fatal(err)
	}
	setting := store.AnalyticsEmailSetting{
		Daily:              1,
		Weekly:             1,
		Monthly:            1,
		LastDailySentFor:   "2026-09-19",
		LastWeeklySentFor:  "2026-09-07",
		LastMonthlySentFor: "2026-08",
	}

	got := dueAnalyticsEmailPeriods(setting, time.Date(2026, 9, 20, 3, 15, 0, 0, loc), loc)
	if len(got) != 0 {
		t.Fatalf("periods = %#v, want none because every period was already sent", got)
	}

	setting.LastDailySentFor = ""
	setting.LastWeeklySentFor = ""
	setting.LastMonthlySentFor = ""
	got = dueAnalyticsEmailPeriods(setting, time.Date(2026, 9, 20, 3, 15, 0, 0, loc), loc)
	if len(got) != 3 {
		t.Fatalf("period count = %d, want 3", len(got))
	}

	assertPeriod(t, got[0], "daily", "2026-09-19", "daily report for 2026-09-19", "2026-09-19T00:00:00+04:00", "2026-09-20T00:00:00+04:00")
	assertPeriod(t, got[1], "weekly", "2026-09-07", "weekly report for week of 2026-09-07", "2026-09-07T00:00:00+04:00", "2026-09-14T00:00:00+04:00")
	assertPeriod(t, got[2], "monthly", "2026-08", "monthly report for 2026-08", "2026-08-01T00:00:00+04:00", "2026-09-01T00:00:00+04:00")
}

func TestRenderAnalyticsSummaryUsesSelectedMetricsOnly(t *testing.T) {
	summary := analytics.Summary{
		TotalTrades:  7,
		NetPnl:       123.456,
		WinRate:      0.5,
		ProfitFactor: 1.75,
		AvgTrade:     17.636,
	}

	body := renderAnalyticsSummary(summary, 42.424, []string{"net_pnl", "win_rate", "max_drawdown", "unknown"})
	for _, want := range []string{"Net P&L: 123.46", "Win rate: 50.00%", "Maximum drawdown: 42.42"} {
		if !strings.Contains(body, want) {
			t.Fatalf("summary %q does not contain %q", body, want)
		}
	}
	for _, unwanted := range []string{"Trades:", "Profit factor:", "unknown"} {
		if strings.Contains(body, unwanted) {
			t.Fatalf("summary %q unexpectedly contains %q", body, unwanted)
		}
	}
}

func TestRenderAnalyticsSummaryHandlesEmptySelection(t *testing.T) {
	got := renderAnalyticsSummary(analytics.Summary{}, 0, []string{"does_not_exist"})
	if got != "No analytics metrics selected." {
		t.Fatalf("summary = %q", got)
	}
}

func assertPeriod(t *testing.T, got analyticsEmailPeriod, frequency, key, label, from, to string) {
	t.Helper()
	if got.frequency != frequency || got.key != key || got.label != label {
		t.Fatalf("period identity = (%q, %q, %q), want (%q, %q, %q)", got.frequency, got.key, got.label, frequency, key, label)
	}
	if got.from.Format(time.RFC3339) != from {
		t.Fatalf("%s from = %s, want %s", frequency, got.from.Format(time.RFC3339), from)
	}
	if got.to.Format(time.RFC3339) != to {
		t.Fatalf("%s to = %s, want %s", frequency, got.to.Format(time.RFC3339), to)
	}
}
