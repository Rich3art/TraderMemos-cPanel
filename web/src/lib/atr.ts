/** Average True Range, and a rough "how long to reach the target" figure built on it. */

export const ATR_PERIOD = 14;

interface Bar {
  time: number;
  high: number;
  low: number;
  close: number;
}

/** Wilder's ATR. The first value lands on the `period`-th bar. */
export function atrSeries(bars: Bar[], period = ATR_PERIOD): { time: number; value: number }[] {
  const out: { time: number; value: number }[] = [];
  let atr = 0;
  for (let i = 0; i < bars.length; i++) {
    const bar = bars[i]!;
    const prevClose = i > 0 ? bars[i - 1]!.close : null;
    const range =
      prevClose == null
        ? bar.high - bar.low
        : Math.max(
            bar.high - bar.low,
            Math.abs(bar.high - prevClose),
            Math.abs(bar.low - prevClose),
          );
    if (i < period) {
      atr += range / period;
    } else {
      atr = (atr * (period - 1) + range) / period;
    }
    if (i >= period - 1) out.push({ time: bar.time, value: atr });
  }
  return out;
}

/** Decimal places that keep a small ATR (forex, micro-priced coins) readable. */
export function atrPrecision(atr: number) {
  if (atr >= 1) return 2;
  if (atr >= 0.01) return 4;
  return 6;
}

export interface TargetEstimate {
  atr: number;
  /** Distance from entry to target, in ATRs. */
  atrMultiple: number;
  minBars: number;
  maxBars: number;
  minSeconds: number;
  maxSeconds: number;
}

/**
 * An illustration, not a forecast. The fast case assumes price gains one ATR
 * towards the target every bar; the slow case assumes it wanders, where the
 * bars needed grow with the square of the distance.
 *
 * Bars are turned into calendar time using the spacing of the loaded bars, so
 * nights and weekends are counted for markets that close.
 */
export function estimateTimeToTarget(
  bars: Bar[],
  entryPrice: number | null | undefined,
  targetPrice: number | null | undefined,
): TargetEstimate | null {
  if (entryPrice == null || targetPrice == null) return null;
  const atr = atrSeries(bars).at(-1)?.value;
  const distance = Math.abs(targetPrice - entryPrice);
  if (!atr || atr <= 0 || distance <= 0 || bars.length < 2) return null;
  const secondsPerBar = (bars.at(-1)!.time - bars[0]!.time) / (bars.length - 1);
  if (secondsPerBar <= 0) return null;
  const atrMultiple = distance / atr;
  const minBars = Math.max(1, Math.round(atrMultiple));
  const maxBars = Math.max(minBars + 1, Math.round(Math.max(atrMultiple ** 2, atrMultiple * 3)));
  return {
    atr,
    atrMultiple,
    minBars,
    maxBars,
    minSeconds: minBars * secondsPerBar,
    maxSeconds: maxBars * secondsPerBar,
  };
}

const UNITS = [
  { name: "month", seconds: 2_629_800 },
  { name: "week", seconds: 604_800 },
  { name: "day", seconds: 86_400 },
  { name: "hour", seconds: 3_600 },
  { name: "minute", seconds: 60 },
] as const;

function largestUnit(seconds: number) {
  // Stay in the smaller unit until there are two of the larger one.
  return UNITS.find((u) => seconds >= u.seconds * 2) ?? UNITS[UNITS.length - 1]!;
}

/** "4 hours – 3 days", "2–8 days". */
export function formatDurationRange(minSeconds: number, maxSeconds: number) {
  const low = largestUnit(minSeconds);
  const high = largestUnit(maxSeconds);
  const lowCount = Math.max(1, Math.round(minSeconds / low.seconds));
  const highCount = Math.max(1, Math.round(maxSeconds / high.seconds));
  const plural = (n: number, unit: string) => `${n} ${unit}${n === 1 ? "" : "s"}`;
  if (low.name === high.name) {
    return lowCount === highCount
      ? plural(lowCount, low.name)
      : `${lowCount}–${plural(highCount, high.name)}`;
  }
  return `${plural(lowCount, low.name)} – ${plural(highCount, high.name)}`;
}
