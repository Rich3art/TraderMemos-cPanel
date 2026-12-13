import { useEffect, useMemo, useState } from "react";
import type { BarInterval } from "@/lib/api/market";
import type { TradeDetail } from "@/lib/api/types";
import { defaultBarInterval, isChartableSymbol, useMarketBars } from "@/lib/hooks/useMarketBars";
import { intlLocale } from "@/lib/locale";
import { Modal } from "@/components/Modal";
import { Button } from "@/components/ui/button";
import { ReplayControls } from "./ReplayControls";
import { ReplayHeartbeat } from "./ReplayHeartbeat";
import {
  computeReplayPnl,
  detectFillBarMismatch,
  formatReplayBarTime,
  replayCutoff,
} from "./replayPnl";
import { TradeChart } from "./TradeChart";
import { readTradeChartInterval, tradeChartWindow } from "./tradeChartWindow";
import { useReplayController } from "./useReplayController";

function modalChartHeight(): number {
  if (typeof globalThis.window === "undefined") return 480;
  return Math.min(Math.round(globalThis.window.innerHeight * 0.65), 560);
}

export function TradeChartSection({ trade }: { trade: TradeDetail }) {
  const [interval, setInterval] = useState<BarInterval>(
    () =>
      readTradeChartInterval(trade.id) ??
      defaultBarInterval(trade.opened_at, trade.closed_at ?? new Date().toISOString()),
  );
  const range = useMemo(
    () => tradeChartWindow(trade.opened_at, trade.closed_at, interval),
    [trade.opened_at, trade.closed_at, interval],
  );
  const [expanded, setExpanded] = useState(false);
  const [expandedHeight, setExpandedHeight] = useState(480);
  const [chartLoaded, setChartLoaded] = useState(true);

  const chartable = isChartableSymbol(trade.symbol);
  const barsQ = useMarketBars({
    symbol: trade.symbol,
    instrument_type: trade.instrument_type,
    from: range.from,
    to: range.to,
    interval,
    enabled: chartable && chartLoaded,
  });

  const showUnavailable = !chartable;
  const showEmpty =
    chartLoaded && chartable && !barsQ.isLoading && (barsQ.data?.bars.length ?? 0) === 0;
  const canExpand = chartLoaded && chartable && !showUnavailable;

  const bars = chartLoaded ? barsQ.data?.bars : undefined;
  const replay = useReplayController(bars?.length ?? 0);
  const canReplay = chartLoaded && chartable && !showEmpty && (bars?.length ?? 0) > 1;
  const cursorBar = replay.active ? bars?.[replay.cursor] : undefined;
  const replayUpTo = cursorBar && bars ? replayCutoff(bars, replay.cursor, interval) : null;
  const replayPnl = useMemo(
    () =>
      replay.active && bars ? computeReplayPnl(trade.fills, bars, replay.cursor, interval) : null,
    [replay.active, replay.cursor, bars, trade.fills, interval],
  );
  const priceMismatch = useMemo(
    () => (replay.active && bars ? detectFillBarMismatch(trade.fills, bars, interval) : false),
    [replay.active, bars, trade.fills, interval],
  );

  useEffect(() => {
    setChartLoaded(true);
    setExpanded(false);
    replay.exit();
  }, [trade.id, trade.symbol]);

  function handleIntervalChange(next: BarInterval) {
    setExpanded(false);
    replay.exit();
    setInterval(next);
  }

  useEffect(() => {
    if (!expanded) return;
    setExpandedHeight(modalChartHeight());
    function onResize() {
      setExpandedHeight(modalChartHeight());
    }
    globalThis.window.addEventListener("resize", onResize);
    return () => globalThis.window.removeEventListener("resize", onResize);
  }, [expanded]);

  const chartProps = {
    symbol: trade.symbol,
    bars,
    fills: trade.fills,
    loading: chartLoaded && barsQ.isLoading,
    error: chartLoaded && barsQ.isError,
    errorMessage: showUnavailable
      ? "Chart unavailable for this symbol."
      : !chartLoaded
        ? "Click Load chart to fetch market data."
        : showEmpty
          ? "No market data for this window."
          : barsQ.error instanceof Error
            ? barsQ.error.message
            : undefined,
    targetPrice: trade.target_price,
    stopPrice: trade.stop_price,
    entryPrice: trade.avg_entry_price,
    interval,
    onIntervalChange: handleIntervalChange,
    empty: showUnavailable || !chartLoaded || showEmpty,
    hideIntervalWhenEmpty: showUnavailable,
    replayUpTo,
    replayActive: replay.active,
    onToggleReplay: canReplay ? () => (replay.active ? replay.exit() : replay.start()) : undefined,
    drawingTools: true,
    targetEstimate: !trade.closed_at,
    annotationScope: { entityType: "trade" as const, entityId: trade.id },
  };

  const replayControls = replay.active && cursorBar && bars && (
    <>
      <ReplayHeartbeat fills={trade.fills} bars={bars} interval={interval} cursor={replay.cursor} />
      <ReplayControls
        controller={replay}
        barCount={bars.length}
        timeLabel={formatReplayBarTime(cursorBar.time, interval, intlLocale())}
        pnl={replayPnl}
        fillTotal={trade.fills.length}
        currency={trade.pnl_currency}
        priceMismatch={priceMismatch}
      />
    </>
  );

  return (
    <div className="flex flex-col gap-3 px-4 pb-4">
      {!chartLoaded ? (
        <div className="rounded-lg border border-border bg-card p-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <div className="text-sm font-medium text-foreground">Market chart</div>
              <div className="mt-1 text-xs text-muted-foreground">
                {showUnavailable
                  ? "Chart unavailable for this symbol."
                  : "Load market data when you need the chart."}
              </div>
            </div>
            <Button
              size="sm"
              variant="soft"
              disabled={!chartable}
              onClick={() => setChartLoaded(true)}
            >
              Load chart
            </Button>
          </div>
        </div>
      ) : (
        <TradeChart {...chartProps} onExpand={canExpand ? () => setExpanded(true) : undefined} />
      )}
      {!expanded && replayControls}
      <Modal
        open={expanded}
        onOpenChange={setExpanded}
        title={`${trade.symbol} chart`}
        className="z-[70] max-h-[min(92vh,920px)] max-w-[min(1100px,96vw)]"
        overlayClassName="z-[60]"
        bodyClassName="p-4"
      >
        <div className="flex flex-col gap-3">
          <TradeChart {...chartProps} height={expandedHeight} hideHeaderLabel />
          {expanded && replayControls}
        </div>
      </Modal>
    </div>
  );
}
