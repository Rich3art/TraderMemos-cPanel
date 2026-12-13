import { useEffect, useMemo, useState } from "react";
import type { BarInterval } from "@/lib/api/market";
import { isChartableSymbol, snapChartTime, useMarketBars } from "@/lib/hooks/useMarketBars";
import { TradeChart } from "./TradeChart";
import { CHART_LOOKBACK_MS } from "./tradeChartWindow";

/**
 * Chart inside the New Trade form. Loads by itself once the symbol stops
 * changing. Drawings are kept in the browser until the trade is saved.
 */
export function NewTradeChart({
  symbol,
  instrumentType,
  entryPrice,
  stopPrice,
  targetPrice,
  interval,
  onIntervalChange,
}: {
  symbol: string;
  instrumentType: string;
  entryPrice: number | null;
  stopPrice: number | null;
  targetPrice: number | null;
  interval: BarInterval;
  onIntervalChange: (interval: BarInterval) => void;
}) {
  const typed = symbol.trim().toUpperCase();
  const [settled, setSettled] = useState(typed);
  useEffect(() => {
    const id = window.setTimeout(() => setSettled(typed), 700);
    return () => window.clearTimeout(id);
  }, [typed]);

  const range = useMemo(() => {
    const to = new Date();
    const from = new Date(to.getTime() - CHART_LOOKBACK_MS[interval]);
    return { from: snapChartTime(from.toISOString()), to: snapChartTime(to.toISOString()) };
  }, [interval, settled]);

  const chartable = isChartableSymbol(settled) && settled === typed;
  const barsQ = useMarketBars({
    symbol: settled,
    instrument_type: instrumentType,
    from: range.from,
    to: range.to,
    interval,
    enabled: chartable,
  });

  if (!chartable) return null;
  const empty = !barsQ.isLoading && (barsQ.data?.bars.length ?? 0) === 0;

  return (
    <TradeChart
      symbol={settled}
      bars={barsQ.data?.bars}
      fills={[]}
      loading={barsQ.isLoading}
      error={barsQ.isError}
      empty={empty}
      errorMessage={
        barsQ.error instanceof Error
          ? barsQ.error.message
          : empty
            ? `No price data found for ${settled}.`
            : undefined
      }
      entryPrice={entryPrice}
      stopPrice={stopPrice}
      targetPrice={targetPrice}
      interval={interval}
      onIntervalChange={onIntervalChange}
      height={300}
      drawingTools
      targetEstimate
    />
  );
}
