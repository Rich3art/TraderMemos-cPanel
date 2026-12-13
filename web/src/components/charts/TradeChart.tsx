import {
  CandlestickSeries,
  ColorType,
  createChart,
  createSeriesMarkers,
  LineSeries,
  type IChartApi,
  type ISeriesApi,
  type SeriesMarker,
  type Time,
} from "lightweight-charts";
import {
  Activity,
  ArrowUpRight,
  ChartCandlestick,
  Maximize2,
  MoveUpRight,
  MousePointer2,
  MoveHorizontal,
  MoveVertical,
  Play,
  Redo2,
  Save,
  Slash,
  Square,
  Trash2,
  Undo2,
  X,
} from "lucide-react";
import {
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
  type PointerEvent,
  type SetStateAction,
} from "react";
import type { Execution } from "@/lib/api/types";
import { chartAnnotationsApi, type ChartAnnotationScope } from "@/lib/api/chartAnnotations";
import type { MarketBar, BarInterval } from "@/lib/api/market";
import {
  ATR_PERIOD,
  atrPrecision,
  atrSeries,
  estimateTimeToTarget,
  formatDurationRange,
} from "@/lib/atr";
import { cn } from "@/lib/cn";
import { SegmentedControl } from "@/components/SegmentedControl";
import { Skeleton } from "@/components/Skeleton";
import { Button } from "@/components/ui/button";
import { barsToCandlestickData } from "./barsToCandlestickData";
import { utcSecToChartTime } from "./chartTime";
import { drawingStorageKey } from "./tradeChartWindow";
import { ChartLineAlerts } from "./ChartLineAlerts";
import { rayEnd } from "./rayGeometry";
import { BAR_INTERVALS, tradeChartTheme } from "./tradeChartTheme";

/** The fill fields the chart draws — synthetic backtest fills qualify too. */
export type ChartFill = Pick<Execution, "side" | "quantity" | "price" | "executed_at">;

type PointToPointDrawingType =
  | "trendline"
  | "ray"
  | "rectangle"
  | "arrow"
  | "curved-arrow"
  | "fib-projection";

type DrawingTool = "select" | "horizontal" | "vertical" | PointToPointDrawingType;

export type ChartDrawing =
  | { id: string; type: PointToPointDrawingType; from: DrawingPoint; to: DrawingPoint }
  | { id: string; type: "horizontal"; price: number }
  | { id: string; type: "vertical"; time: number };

type DrawingPoint = { time: number; price: number };

type DraftDrawing = { type: PointToPointDrawingType; from: DrawingPoint; to: DrawingPoint };

const DRAWING_COLOR = "#38bdf8";
const DRAWING_FILL = "rgba(56, 189, 248, 0.12)";
const FIB_LEVELS = [0, 0.618, 1, 1.272, 1.618, 2.618] as const;
const ATR_PANE_HEIGHT = 80;
const ATR_COLOR = "#f59e0b";
const ATR_STORAGE_KEY = "tradermemos-chart-atr";

function readAtrPreference() {
  try {
    return localStorage.getItem(ATR_STORAGE_KEY) !== "off";
  } catch {
    return true;
  }
}

export { drawingStorageKey };

export function readStoredChartDrawings(symbol: string, interval: BarInterval): ChartDrawing[] {
  try {
    const parsed = JSON.parse(
      localStorage.getItem(drawingStorageKey(symbol, interval)) ?? "[]",
    ) as unknown;
    return Array.isArray(parsed) ? parsed.filter(isChartDrawing) : [];
  } catch {
    return [];
  }
}

export function clearStoredChartDrawings(symbol: string, interval: BarInterval) {
  try {
    localStorage.removeItem(drawingStorageKey(symbol, interval));
  } catch {
    // Local drawing persistence is best-effort.
  }
}

function isDrawingTool(value: string): value is DrawingTool {
  return [
    "select",
    "trendline",
    "ray",
    "horizontal",
    "vertical",
    "rectangle",
    "arrow",
    "curved-arrow",
    "fib-projection",
  ].includes(value);
}

function isPointToPointDrawingType(value: string): value is PointToPointDrawingType {
  return ["trendline", "ray", "rectangle", "arrow", "curved-arrow", "fib-projection"].includes(
    value,
  );
}

function isChartDrawing(value: unknown): value is ChartDrawing {
  if (!value || typeof value !== "object") return false;
  const d = value as Partial<ChartDrawing>;
  if (typeof d.id !== "string" || typeof d.type !== "string") return false;
  if (d.type === "horizontal") return typeof d.price === "number";
  if (d.type === "vertical") return typeof d.time === "number";
  if (isPointToPointDrawingType(d.type)) {
    const maybe = d as Partial<Extract<ChartDrawing, { type: PointToPointDrawingType }>>;
    return Boolean(
      maybe.from &&
      maybe.to &&
      typeof maybe.from.time === "number" &&
      typeof maybe.from.price === "number" &&
      typeof maybe.to.time === "number" &&
      typeof maybe.to.price === "number",
    );
  }
  return false;
}

function makeDrawingId() {
  if (typeof crypto !== "undefined" && "randomUUID" in crypto) return crypto.randomUUID();
  return `drawing-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

function fillMarkers(fills: ChartFill[]): SeriesMarker<Time>[] {
  return fills.map((f) => ({
    time: utcSecToChartTime(Math.floor(new Date(f.executed_at).getTime() / 1000)),
    position: f.side === "buy" ? "belowBar" : "aboveBar",
    shape: f.side === "buy" ? "arrowUp" : "arrowDown",
    color: f.side === "buy" ? tradeChartTheme.buyMarker : tradeChartTheme.sellMarker,
    text: `${f.quantity} @ ${f.price}`,
  }));
}

// Matches the Card header on the trade detail page — the chart is one of its
// card blocks, not a differently-branded panel.
const sectionLabelClass = "text-xs font-medium text-muted-foreground";

export interface TradeChartProps {
  symbol: string;
  bars: MarketBar[] | undefined;
  fills: ChartFill[];
  loading?: boolean;
  error?: boolean;
  errorMessage?: string;
  height?: number;
  targetPrice?: number | null;
  stopPrice?: number | null;
  entryPrice?: number | null;
  interval: BarInterval;
  onIntervalChange?: (interval: BarInterval) => void;
  className?: string;
  empty?: boolean;
  /** When true, hide interval chips on empty (non-chartable symbols). */
  hideIntervalWhenEmpty?: boolean;
  /** Opens an expanded modal. Omit when already expanded. */
  onExpand?: () => void;
  /** Hide the CHART label + expand row chrome (modal embeds its own title). */
  hideHeaderLabel?: boolean;
  /**
   * Replay cursor — exclusive end in unix seconds (UTC). Bars opening at or
   * after it are painted transparent and their fill markers hidden, so the
   * time axis stays full-width while candles reveal progressively.
   */
  replayUpTo?: number | null;
  /** Toggles replay mode; renders a play/exit button in the header. */
  onToggleReplay?: () => void;
  replayActive?: boolean;
  /** Enables local chart drawing tools. Drawings are saved per symbol and interval in this browser. */
  drawingTools?: boolean;
  /** Persists drawings against the authenticated setup/trade/playbook/chart context. */
  annotationScope?: ChartAnnotationScope | null;
  /** Shows a rough time-to-target under the chart. Only useful while a trade is open. */
  targetEstimate?: boolean;
}

export function TradeChart({
  symbol: _symbol,
  bars,
  fills,
  loading = false,
  error = false,
  errorMessage,
  height = 280,
  targetPrice,
  stopPrice,
  entryPrice,
  interval,
  onIntervalChange,
  className,
  empty = false,
  hideIntervalWhenEmpty = false,
  onExpand,
  hideHeaderLabel = false,
  replayUpTo = null,
  onToggleReplay,
  replayActive = false,
  drawingTools = false,
  annotationScope = null,
  targetEstimate = false,
}: TradeChartProps) {
  const symbol = _symbol.trim().toUpperCase();
  const containerRef = useRef<HTMLDivElement>(null);
  const chartRef = useRef<IChartApi | null>(null);
  const seriesRef = useRef<ISeriesApi<"Candlestick"> | null>(null);
  const markersRef = useRef<ReturnType<typeof createSeriesMarkers<Time>> | null>(null);
  const fitKeyRef = useRef<string | null>(null);
  // Price range of the bars revealed so far; null when not replaying.
  const replayRangeRef = useRef<{ lo: number; hi: number } | null>(null);
  const drawingButtonGroupId = useId();
  const [ready, setReady] = useState(false);
  const [activeTool, setActiveTool] = useState<DrawingTool>("select");
  const [drawings, setDrawings] = useState<ChartDrawing[]>([]);
  const [draft, setDraft] = useState<DraftDrawing | null>(null);
  // Which symbol and interval `drawings` were loaded for. Until it matches,
  // writing them out would replace the stored drawings with the wrong list.
  const [loadedKey, setLoadedKey] = useState("");
  const [drawingsDirty, setDrawingsDirty] = useState(false);
  const [annotationsLoading, setAnnotationsLoading] = useState(false);
  const [annotationsSaving, setAnnotationsSaving] = useState(false);
  const [annotationsError, setAnnotationsError] = useState("");
  // Overlay positions come from the chart's scales, so re-render when they move.
  const [, setViewport] = useState(0);
  const [alertFor, setAlertFor] = useState<string | null>(null);
  const atrSeriesRef = useRef<ISeriesApi<"Line"> | null>(null);
  const [atrOn, setAtrOn] = useState(readAtrPreference);
  // Height of the price pane once the ATR pane sits under it.
  const [pricePaneHeight, setPricePaneHeight] = useState<number | null>(null);
  // Replay hides the bars still to come, so they must not feed the ATR either.
  const shownBars = useMemo(
    () => (replayUpTo == null ? (bars ?? []) : (bars ?? []).filter((b) => b.time < replayUpTo)),
    [bars, replayUpTo],
  );
  const atrPoints = useMemo(() => atrSeries(shownBars), [shownBars]);
  const latestAtr = atrPoints.at(-1)?.value ?? null;
  const showAtr = atrOn && latestAtr != null;
  const chartHeight = showAtr ? height + ATR_PANE_HEIGHT : height;
  const estimate = useMemo(
    () => (targetEstimate ? estimateTimeToTarget(shownBars, entryPrice, targetPrice) : null),
    [targetEstimate, shownBars, entryPrice, targetPrice],
  );

  function toggleAtr() {
    setAtrOn((on) => {
      try {
        localStorage.setItem(ATR_STORAGE_KEY, on ? "off" : "on");
      } catch {
        // Best-effort.
      }
      return !on;
    });
  }

  const showInterval = Boolean(onIntervalChange) && !(hideIntervalWhenEmpty && empty);
  const overlayMessage = loading
    ? null
    : error
      ? (errorMessage ?? "Chart data unavailable.")
      : empty
        ? (errorMessage ?? "No chart data.")
        : bars && bars.length === 0
          ? "No bars for this window."
          : null;
  const canDraw = drawingTools && ready && !loading && !overlayMessage;
  const drawingKey = useMemo(() => drawingStorageKey(symbol, interval), [symbol, interval]);
  const annotationEntityKey =
    annotationScope && annotationScope.entityId
      ? `${annotationScope.entityType}:${annotationScope.entityId}`
      : "";

  useEffect(() => {
    if (!drawingTools) return;
    let cancelled = false;
    async function loadDrawings() {
      setDraft(null);
      setAnnotationsError("");
      if (!annotationScope?.entityId) {
        setDrawings(readStoredChartDrawings(symbol, interval));
        setLoadedKey(drawingKey);
        setDrawingsDirty(false);
        return;
      }
      setAnnotationsLoading(true);
      try {
        const record = await chartAnnotationsApi.get<ChartDrawing>(
          annotationScope,
          symbol,
          interval,
        );
        if (cancelled) return;
        const serverDrawings = Array.isArray(record.drawings)
          ? record.drawings.filter(isChartDrawing)
          : [];
        const fallbackDrawings = readStoredChartDrawings(symbol, interval);
        setDrawings(serverDrawings.length > 0 ? serverDrawings : fallbackDrawings);
        setLoadedKey(drawingKey);
        setDrawingsDirty(serverDrawings.length === 0 && fallbackDrawings.length > 0);
      } catch {
        if (cancelled) return;
        setDrawings(readStoredChartDrawings(symbol, interval));
        setLoadedKey(drawingKey);
        setDrawingsDirty(false);
        setAnnotationsError("Could not load saved annotations.");
      } finally {
        if (!cancelled) setAnnotationsLoading(false);
      }
    }
    void loadDrawings();
    return () => {
      cancelled = true;
    };
  }, [annotationEntityKey, drawingKey, drawingTools, interval, symbol]);

  useEffect(() => {
    if (!drawingTools || loadedKey !== drawingKey) return;
    try {
      localStorage.setItem(drawingKey, JSON.stringify(drawings));
    } catch {
      // Local drawing persistence is best-effort.
    }
  }, [drawingKey, drawingTools, drawings, loadedKey]);

  function setChartDrawings(next: SetStateAction<ChartDrawing[]>) {
    setDrawings((prev) => {
      const resolved =
        typeof next === "function"
          ? (next as (current: ChartDrawing[]) => ChartDrawing[])(prev)
          : next;
      setDrawingsDirty(true);
      setAnnotationsError("");
      return resolved;
    });
  }

  function eventToPoint(e: PointerEvent<HTMLDivElement>): DrawingPoint | null {
    const el = containerRef.current;
    const chart = chartRef.current;
    const series = seriesRef.current;
    if (!el || !chart || !series) return null;
    const rect = el.getBoundingClientRect();
    const x = e.clientX - rect.left;
    const y = e.clientY - rect.top;
    const time = chart.timeScale().coordinateToTime(x);
    const price = series.coordinateToPrice(y);
    if (time == null || price == null) return null;
    return { time: Number(time), price };
  }

  function drawingPointToXY(point: DrawingPoint) {
    const chart = chartRef.current;
    const series = seriesRef.current;
    const x = chart?.timeScale().timeToCoordinate(point.time as Time);
    const y = series?.priceToCoordinate(point.price);
    if (x == null || y == null) return null;
    return { x, y };
  }

  function priceToY(price: number) {
    return seriesRef.current?.priceToCoordinate(price) ?? null;
  }

  function timeToX(time: number) {
    return chartRef.current?.timeScale().timeToCoordinate(time as Time) ?? null;
  }

  const svgId = useId().replace(/:/g, "");
  const arrowMarkerId = `${svgId}-drawing-arrow`;

  function handleDrawingPointerDown(e: PointerEvent<HTMLDivElement>) {
    if (!canDraw || activeTool === "select") return;
    const point = eventToPoint(e);
    if (!point) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    if (activeTool === "horizontal") {
      setChartDrawings((prev) => [
        ...prev,
        { id: makeDrawingId(), type: "horizontal", price: point.price },
      ]);
      return;
    }
    if (activeTool === "vertical") {
      setChartDrawings((prev) => [
        ...prev,
        { id: makeDrawingId(), type: "vertical", time: point.time },
      ]);
      return;
    }
    setDraft({ type: activeTool, from: point, to: point });
  }

  function handleDrawingPointerMove(e: PointerEvent<HTMLDivElement>) {
    if (!canDraw || !draft) return;
    const point = eventToPoint(e);
    if (!point) return;
    setDraft((cur) => (cur ? { ...cur, to: point } : null));
  }

  function handleDrawingPointerUp(e: PointerEvent<HTMLDivElement>) {
    if (!canDraw || !draft) return;
    const point = eventToPoint(e);
    e.currentTarget.releasePointerCapture(e.pointerId);
    if (!point) {
      setDraft(null);
      return;
    }
    const done = { ...draft, id: makeDrawingId(), to: point } as ChartDrawing;
    setChartDrawings((prev) => [...prev, done]);
    setDraft(null);
  }

  function undoDrawing() {
    setChartDrawings((prev) => prev.slice(0, -1));
    setDraft(null);
  }

  function clearDrawings() {
    setChartDrawings([]);
    setDraft(null);
  }

  async function saveAnnotations() {
    if (!drawingTools || !annotationScope?.entityId) {
      setDrawingsDirty(false);
      return;
    }
    setAnnotationsSaving(true);
    setAnnotationsError("");
    try {
      const record = await chartAnnotationsApi.save<ChartDrawing>(
        annotationScope,
        symbol,
        interval,
        drawings,
      );
      const savedDrawings = Array.isArray(record.drawings)
        ? record.drawings.filter(isChartDrawing)
        : drawings;
      setDrawings(savedDrawings);
      setDrawingsDirty(false);
    } catch {
      setAnnotationsError("Could not save annotations.");
    } finally {
      setAnnotationsSaving(false);
    }
  }

  function renderDrawing(drawing: ChartDrawing | DraftDrawing, key: string) {
    if (drawing.type === "horizontal") {
      const y = priceToY(drawing.price);
      if (y == null) return null;
      return (
        <line key={key} x1={0} x2="100%" y1={y} y2={y} stroke={DRAWING_COLOR} strokeWidth={1.5} />
      );
    }
    if (drawing.type === "vertical") {
      const x = timeToX(drawing.time);
      if (x == null) return null;
      return (
        <line key={key} x1={x} x2={x} y1={0} y2="100%" stroke={DRAWING_COLOR} strokeWidth={1.5} />
      );
    }
    const from = drawingPointToXY(drawing.from);
    const to = drawingPointToXY(drawing.to);
    if (!from || !to) return null;
    if (drawing.type === "rectangle") {
      const x = Math.min(from.x, to.x);
      const y = Math.min(from.y, to.y);
      return (
        <rect
          key={key}
          x={x}
          y={y}
          width={Math.abs(to.x - from.x)}
          height={Math.abs(to.y - from.y)}
          fill={DRAWING_FILL}
          stroke={DRAWING_COLOR}
          strokeWidth={1.5}
        />
      );
    }
    if (drawing.type === "ray") {
      const end = rayEnd(from, to);
      return (
        <line
          key={key}
          data-drawing="ray"
          x1={from.x}
          y1={from.y}
          x2={end.x}
          y2={end.y}
          stroke={DRAWING_COLOR}
          strokeWidth={1.8}
        />
      );
    }
    if (drawing.type === "arrow") {
      return (
        <line
          key={key}
          x1={from.x}
          y1={from.y}
          x2={to.x}
          y2={to.y}
          stroke={DRAWING_COLOR}
          strokeWidth={1.8}
          markerEnd={`url(#${arrowMarkerId})`}
        />
      );
    }
    if (drawing.type === "curved-arrow") {
      const dx = to.x - from.x;
      const dy = to.y - from.y;
      const len = Math.max(Math.hypot(dx, dy), 1);
      const bend = Math.min(Math.max(len * 0.25, 24), 80);
      const cx = (from.x + to.x) / 2 - (dy / len) * bend;
      const cy = (from.y + to.y) / 2 + (dx / len) * bend;
      return (
        <path
          key={key}
          d={`M ${from.x} ${from.y} Q ${cx} ${cy} ${to.x} ${to.y}`}
          fill="none"
          stroke={DRAWING_COLOR}
          strokeWidth={1.8}
          markerEnd={`url(#${arrowMarkerId})`}
        />
      );
    }
    if (drawing.type === "fib-projection") {
      const width = containerRef.current?.clientWidth ?? 0;
      const projection = drawing.to.price - drawing.from.price;
      const lineStart = Math.min(from.x, to.x);
      const lineEnd = width > 0 ? width : "100%";
      const labelX =
        width > 0 ? Math.min(Math.max(to.x + 8, 6), Math.max(width - 74, 6)) : to.x + 8;
      return (
        <g key={key}>
          <line
            x1={from.x}
            y1={from.y}
            x2={to.x}
            y2={to.y}
            stroke={DRAWING_COLOR}
            strokeWidth={1.4}
            strokeDasharray="4 4"
          />
          {FIB_LEVELS.map((level) => {
            const price = drawing.to.price + projection * level;
            const y = priceToY(price);
            if (y == null) return null;
            return (
              <g key={level}>
                <line
                  x1={lineStart}
                  x2={lineEnd}
                  y1={y}
                  y2={y}
                  stroke={DRAWING_COLOR}
                  strokeWidth={1.1}
                  strokeOpacity={level === 0 || level === 1 ? 0.95 : 0.7}
                />
                <text
                  x={labelX}
                  y={y - 4}
                  fill={DRAWING_COLOR}
                  fontSize={11}
                  paintOrder="stroke"
                  stroke="rgba(15, 23, 42, 0.85)"
                  strokeWidth={3}
                >
                  {level.toFixed(level === 0 || level === 1 ? 0 : 3)}
                </text>
              </g>
            );
          })}
        </g>
      );
    }
    return (
      <line
        key={key}
        x1={from.x}
        y1={from.y}
        x2={to.x}
        y2={to.y}
        stroke={DRAWING_COLOR}
        strokeWidth={1.8}
      />
    );
  }

  /** A wide invisible stroke over a line: click it to add an alert. */
  function renderHitArea(drawing: ChartDrawing) {
    if (activeTool !== "select") return null;
    const common = {
      stroke: "transparent",
      strokeWidth: 10,
      className: "pointer-events-auto cursor-pointer",
      onClick: () => setAlertFor(drawing.id),
      "data-hit": drawing.type,
    };
    if (drawing.type === "horizontal") {
      const y = priceToY(drawing.price);
      return y == null ? null : <line x1={0} x2="100%" y1={y} y2={y} {...common} />;
    }
    if (drawing.type !== "trendline" && drawing.type !== "ray" && drawing.type !== "arrow")
      return null;
    const from = drawingPointToXY(drawing.from);
    const to = drawingPointToXY(drawing.to);
    if (!from || !to) return null;
    const end = drawing.type === "ray" ? rayEnd(from, to) : to;
    return <line x1={from.x} y1={from.y} x2={end.x} y2={end.y} {...common} />;
  }

  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    const chart = createChart(el, {
      width: el.clientWidth,
      height,
      layout: {
        background: { type: ColorType.Solid, color: tradeChartTheme.background },
        textColor: tradeChartTheme.text,
        fontSize: 11,
      },
      grid: {
        vertLines: { color: tradeChartTheme.grid },
        horzLines: { color: tradeChartTheme.grid },
      },
      rightPriceScale: { borderColor: tradeChartTheme.border },
      timeScale: { borderColor: tradeChartTheme.border, timeVisible: true, secondsVisible: false },
      crosshair: { vertLine: { labelVisible: true }, horzLine: { labelVisible: true } },
    });
    const series = chart.addSeries(CandlestickSeries, {
      upColor: tradeChartTheme.up,
      downColor: tradeChartTheme.down,
      borderUpColor: tradeChartTheme.up,
      borderDownColor: tradeChartTheme.down,
      wickUpColor: tradeChartTheme.up,
      wickDownColor: tradeChartTheme.down,
      // During replay, scale to the revealed bars only — the full-series
      // default would leak the not-yet-shown price range.
      autoscaleInfoProvider: (
        base: () => { priceRange: { minValue: number; maxValue: number } } | null,
      ) => {
        const r = replayRangeRef.current;
        if (!r) return base();
        return { priceRange: { minValue: r.lo, maxValue: r.hi } };
      },
    });

    chartRef.current = chart;
    seriesRef.current = series;
    const redraw = () => setViewport((n) => n + 1);
    chart.timeScale().subscribeVisibleLogicalRangeChange?.(redraw);
    fitKeyRef.current = null;
    setReady(true);

    const ro = new ResizeObserver((entries) => {
      const w = entries[0]?.contentRect.width;
      if (w && w > 0) chart.applyOptions({ width: w });
    });
    ro.observe(el);

    return () => {
      ro.disconnect();
      chart.timeScale().unsubscribeVisibleLogicalRangeChange?.(redraw);
      chart.remove();
      chartRef.current = null;
      seriesRef.current = null;
      atrSeriesRef.current = null;
      markersRef.current = null;
      setReady(false);
    };
  }, [height]);

  useEffect(() => {
    const series = seriesRef.current;
    const chart = chartRef.current;
    if (!ready || !series || !chart) return;

    if (!bars || bars.length === 0) {
      series.setData([]);
      return;
    }

    let points = barsToCandlestickData(bars, interval);
    let visibleFills = fills;
    if (replayUpTo != null) {
      // Hide not-yet-reached bars by painting them transparent. Lightweight
      // Charts drops trailing whitespace points, so swapping them for
      // whitespace would collapse the time axis instead of holding it steady.
      const cut = utcSecToChartTime(replayUpTo) as number;
      const hidden = "rgba(0,0,0,0)";
      points = points.map((p) =>
        "open" in p && (p.time as number) >= cut
          ? { ...p, color: hidden, borderColor: hidden, wickColor: hidden }
          : p,
      );
      visibleFills = fills.filter(
        (f) => Math.floor(new Date(f.executed_at).getTime() / 1000) < replayUpTo,
      );
      let lo = Number.POSITIVE_INFINITY;
      let hi = Number.NEGATIVE_INFINITY;
      for (const b of bars) {
        if (b.time < replayUpTo) {
          lo = Math.min(lo, b.low);
          hi = Math.max(hi, b.high);
        }
      }
      replayRangeRef.current = lo <= hi ? { lo, hi } : null;
    } else {
      replayRangeRef.current = null;
    }
    // The last-value label and price line track the final bar's close, which
    // would spoil the replay ending.
    series.applyOptions({
      lastValueVisible: replayUpTo == null,
      priceLineVisible: replayUpTo == null,
    });
    series.setData(points);

    for (const line of series.priceLines()) {
      series.removePriceLine(line);
    }
    if (entryPrice != null) {
      series.createPriceLine({
        price: entryPrice,
        color: tradeChartTheme.entryLine,
        lineWidth: 1,
        lineStyle: 2,
        axisLabelVisible: true,
        title: "Entry",
      });
    }
    if (targetPrice != null) {
      series.createPriceLine({
        price: targetPrice,
        color: tradeChartTheme.targetLine,
        lineWidth: 1,
        lineStyle: 2,
        axisLabelVisible: true,
        title: "Target",
      });
    }
    if (stopPrice != null) {
      series.createPriceLine({
        price: stopPrice,
        color: tradeChartTheme.stopLine,
        lineWidth: 1,
        lineStyle: 2,
        axisLabelVisible: true,
        title: "Stop",
      });
    }

    if (visibleFills.length > 0) {
      const markers = fillMarkers(visibleFills);
      if (markersRef.current) {
        markersRef.current.setMarkers(markers);
      } else {
        markersRef.current = createSeriesMarkers(series, markers);
      }
    } else {
      markersRef.current?.setMarkers([]);
    }

    // Fit only when the bar set changes, not on every replay tick — the
    // whitespaced series keeps the axis full-width, so refitting mid-replay
    // would only clobber the user's zoom.
    const fitKey = `${interval}:${bars.length}:${bars[0]!.time}:${bars.at(-1)!.time}`;
    if (fitKeyRef.current !== fitKey) {
      fitKeyRef.current = fitKey;
      chart.timeScale().fitContent();
    }
  }, [ready, bars, fills, interval, targetPrice, stopPrice, entryPrice, replayUpTo]);

  // The ATR lives in its own pane below the candles, with its own price scale.
  useEffect(() => {
    const chart = chartRef.current;
    if (!ready || !chart) return;
    if (!showAtr) {
      if (atrSeriesRef.current) {
        chart.removeSeries(atrSeriesRef.current);
        atrSeriesRef.current = null;
        chart.applyOptions({ height });
      }
      setPricePaneHeight(null);
      return;
    }
    chart.applyOptions({ height: chartHeight });
    atrSeriesRef.current ??= chart.addSeries(
      LineSeries,
      { color: ATR_COLOR, lineWidth: 1, priceLineVisible: false, title: `ATR ${ATR_PERIOD}` },
      1,
    );
    const precision = atrPrecision(latestAtr);
    atrSeriesRef.current.applyOptions?.({
      priceFormat: { type: "price", precision, minMove: 10 ** -precision },
    });
    atrSeriesRef.current.setData(
      atrPoints.map((p) => ({ time: utcSecToChartTime(p.time), value: p.value })),
    );
    chart.panes?.()[1]?.setHeight(ATR_PANE_HEIGHT);
    // Pane sizes settle on the next frame.
    const frame = requestAnimationFrame(() => {
      setPricePaneHeight(chart.panes?.()[0]?.getHeight() ?? null);
      setViewport((n) => n + 1);
    });
    return () => cancelAnimationFrame(frame);
  }, [ready, showAtr, atrPoints, latestAtr, height, chartHeight]);

  function removeDrawing(id: string) {
    setChartDrawings((prev) => prev.filter((d) => d.id !== id));
  }

  return (
    <div className={cn("flex flex-col gap-2", className)}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        {!hideHeaderLabel && <span className={sectionLabelClass}>Chart</span>}
        <div
          className={cn(
            "flex min-w-0 max-w-full flex-wrap items-center gap-1.5",
            hideHeaderLabel && "w-full justify-between",
          )}
        >
          {showInterval && (
            <SegmentedControl
              value={interval}
              onChange={(v) => onIntervalChange?.(v as BarInterval)}
              options={BAR_INTERVALS}
            />
          )}
          {drawingTools && (
            <div className="flex min-w-0 max-w-full flex-wrap items-center gap-1.5">
              <div
                className="flex max-w-full flex-wrap items-center gap-1 rounded-md bg-muted/70 p-1"
                role="group"
                aria-labelledby={drawingButtonGroupId}
              >
                <span id={drawingButtonGroupId} className="sr-only">
                  Chart drawing tools
                </span>
                {(
                  [
                    ["select", MousePointer2, "Select or pan chart"],
                    ["trendline", Slash, "Draw trendline"],
                    ["ray", MoveUpRight, "Draw ray"],
                    ["horizontal", MoveHorizontal, "Draw horizontal level"],
                    ["vertical", MoveVertical, "Draw vertical marker"],
                    ["rectangle", Square, "Draw rectangle"],
                    ["arrow", ArrowUpRight, "Draw straight arrow"],
                    ["curved-arrow", Redo2, "Draw curved arrow"],
                    ["fib-projection", Activity, "Draw Fibonacci projection"],
                  ] as const
                ).map(([tool, Icon, label]) => {
                  return (
                    <Button
                      key={tool}
                      type="button"
                      variant={activeTool === tool ? "secondary" : "ghost"}
                      size="icon"
                      aria-label={label}
                      title={label}
                      onClick={() => isDrawingTool(tool) && setActiveTool(tool)}
                    >
                      <Icon size={14} strokeWidth={1.5} aria-hidden />
                    </Button>
                  );
                })}
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label="Undo last drawing"
                  title="Undo last drawing"
                  disabled={drawings.length === 0 || annotationsLoading}
                  onClick={undoDrawing}
                >
                  <Undo2 size={14} strokeWidth={1.5} aria-hidden />
                </Button>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label="Clear drawings"
                  title="Clear drawings"
                  disabled={drawings.length === 0 || annotationsLoading}
                  onClick={clearDrawings}
                >
                  <Trash2 size={14} strokeWidth={1.5} aria-hidden />
                </Button>
              </div>
              <Button
                type="button"
                variant={drawingsDirty ? "soft" : "ghost"}
                size="sm"
                aria-label="Save annotations"
                title={
                  annotationScope?.entityId ? "Save annotations" : "Annotations save with setup"
                }
                disabled={
                  annotationsLoading ||
                  annotationsSaving ||
                  (!drawingsDirty && Boolean(annotationScope?.entityId))
                }
                onClick={() => void saveAnnotations()}
                className="h-8 gap-1.5"
              >
                <Save size={14} strokeWidth={1.5} aria-hidden />
                {annotationsSaving
                  ? "Saving..."
                  : annotationScope?.entityId
                    ? "Save annotations"
                    : "Saved locally"}
              </Button>
            </div>
          )}
          <Button
            type="button"
            variant={atrOn ? "secondary" : "ghost"}
            size="sm"
            aria-pressed={atrOn}
            aria-label="Average true range indicator"
            title="Average true range (14)"
            onClick={toggleAtr}
            className="h-8 tabular-nums"
          >
            ATR{showAtr ? ` ${latestAtr.toFixed(atrPrecision(latestAtr))}` : ""}
          </Button>
          {onToggleReplay && (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label={replayActive ? "Exit replay" : "Replay trade"}
              onClick={onToggleReplay}
            >
              {replayActive ? (
                <X size={14} strokeWidth={1.5} aria-hidden />
              ) : (
                <Play size={14} strokeWidth={1.5} aria-hidden />
              )}
            </Button>
          )}
          {onExpand && (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label="Expand chart"
              onClick={onExpand}
            >
              <Maximize2 size={14} strokeWidth={1.5} aria-hidden />
            </Button>
          )}
        </div>
      </div>
      <div className="relative overflow-hidden rounded-md bg-muted" style={{ height: chartHeight }}>
        {loading && (
          <div className="absolute inset-0 z-10 flex items-center justify-center bg-muted/80">
            <Skeleton height={`${height - 24}px`} className="mx-3 w-[calc(100%-1.5rem)]" />
          </div>
        )}
        {!loading && overlayMessage && (
          <div className="pointer-events-none absolute inset-0 z-10 flex items-center justify-center px-4">
            <div className="flex flex-col items-center gap-2 rounded-md bg-muted px-4 py-8">
              <ChartCandlestick
                size={18}
                strokeWidth={1.5}
                className="text-muted-foreground"
                role="img"
                aria-label="No chart data"
              />
              <p className="m-0 text-center text-xs text-muted-foreground">{overlayMessage}</p>
            </div>
          </div>
        )}
        <div ref={containerRef} className="h-full w-full" />
        {drawingTools && (
          <>
            {annotationsError ? (
              <div className="absolute right-2 bottom-2 z-30 rounded-md bg-destructive/10 px-2 py-1 text-[11px] text-destructive">
                {annotationsError}
              </div>
            ) : null}
          </>
        )}
        {drawingTools && (
          <div
            style={
              showAtr && pricePaneHeight ? { bottom: "auto", height: pricePaneHeight } : undefined
            }
            className={cn(
              "absolute inset-0 z-20 overflow-hidden",
              canDraw && activeTool !== "select" ? "cursor-crosshair" : "pointer-events-none",
            )}
            onPointerDown={handleDrawingPointerDown}
            onPointerMove={handleDrawingPointerMove}
            onPointerUp={handleDrawingPointerUp}
            onPointerCancel={() => setDraft(null)}
          >
            <svg className="h-full w-full overflow-visible">
              <defs>
                <marker
                  id={arrowMarkerId}
                  markerWidth="8"
                  markerHeight="8"
                  refX="7"
                  refY="4"
                  orient="auto"
                  markerUnits="strokeWidth"
                >
                  <path d="M 0 0 L 8 4 L 0 8 z" fill={DRAWING_COLOR} />
                </marker>
              </defs>
              {drawings.map((d) => renderDrawing(d, d.id))}
              {drawings.map((d) => (
                <g key={`hit-${d.id}`}>{renderHitArea(d)}</g>
              ))}
              {draft && renderDrawing(draft, "draft")}
            </svg>
          </div>
        )}
      </div>
      {estimate && (
        <div
          role="note"
          aria-label="Estimated time to target"
          className="rounded-lg bg-muted/60 p-3"
        >
          <div className="flex flex-wrap items-baseline justify-between gap-2 text-[13px] font-semibold">
            <span>Time to reach target</span>
            <span className="tabular-nums">
              about {formatDurationRange(estimate.minSeconds, estimate.maxSeconds)}
            </span>
          </div>
          <p className="m-0 mt-1 text-[11px] tabular-nums text-muted-foreground">
            Target is {estimate.atrMultiple.toFixed(1)}× ATR from entry ({estimate.minBars}–
            {estimate.maxBars} candles on {BAR_INTERVALS.find((i) => i.value === interval)?.label}).
            An example only, not a forecast — price may never get there.
          </p>
        </div>
      )}
      {drawingTools && (
        <ChartLineAlerts
          symbol={symbol}
          interval={interval}
          drawings={drawings}
          openFor={alertFor}
          onOpenForChange={setAlertFor}
          onRemoveDrawing={removeDrawing}
        />
      )}
    </div>
  );
}
