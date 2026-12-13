import type { BarInterval } from "@/lib/api/market";
import { snapChartTime } from "@/lib/hooks/useMarketBars";

const DAY = 86_400_000;

/** How much history to show before a trade, per bar size. */
export const CHART_LOOKBACK_MS: Record<BarInterval, number> = {
  "1": DAY,
  "5": 5 * DAY,
  "15": 10 * DAY,
  "60": 30 * DAY,
  "240": 90 * DAY,
  D: 365 * DAY,
};

/** Bars around a trade: context before the entry, and up to now while it is open. */
export function tradeChartWindow(openedAt: string, closedAt: string | null, interval: BarInterval) {
  const lookback = CHART_LOOKBACK_MS[interval];
  const now = Date.now();
  const end = closedAt ? Math.min(new Date(closedAt).getTime() + lookback / 4, now) : now;
  const from = new Date(new Date(openedAt).getTime() - lookback);
  return { from: snapChartTime(from.toISOString()), to: snapChartTime(new Date(end).toISOString()) };
}

const INTERVAL_KEY = "tradermemos-chart-interval:";

const DRAWING_STORAGE_PREFIX = "tradermemos-chart-drawings:";

export function drawingStorageKey(symbol: string, interval: BarInterval) {
  return `${DRAWING_STORAGE_PREFIX}${symbol.trim().toUpperCase()}:${interval}`;
}

/** True if this browser holds lines for the chart, without loading the chart library. */
export function hasStoredChartDrawings(symbol: string, interval: BarInterval) {
  try {
    return (localStorage.getItem(drawingStorageKey(symbol, interval)) ?? "[]") !== "[]";
  } catch {
    return false;
  }
}

export function rememberTradeChartInterval(tradeId: string, interval: BarInterval) {
  try {
    localStorage.setItem(INTERVAL_KEY + tradeId, interval);
  } catch {
    // Best-effort.
  }
}

export function readTradeChartInterval(tradeId: string): BarInterval | null {
  try {
    const v = localStorage.getItem(INTERVAL_KEY + tradeId);
    return v && v in CHART_LOOKBACK_MS ? (v as BarInterval) : null;
  } catch {
    return null;
  }
}
