import { describe, expect, it } from "vite-plus/test";
import { atrSeries, estimateTimeToTarget, formatDurationRange } from "./atr";

const FOUR_HOURS = 14_400;

/** Flat bars with a fixed high-low range of 15. */
const bars = Array.from({ length: 30 }, (_, i) => ({
  time: i * FOUR_HOURS,
  high: 115,
  low: 100,
  close: 107,
}));

describe("atrSeries", () => {
  it("starts on the 14th bar and averages the true range", () => {
    const series = atrSeries(bars);
    expect(series).toHaveLength(17);
    expect(series[0]!.time).toBe(13 * FOUR_HOURS);
    expect(series.at(-1)!.value).toBeCloseTo(15);
  });

  it("counts a gap from the previous close", () => {
    const series = atrSeries(
      [
        { time: 0, high: 10, low: 9, close: 10 },
        { time: 1, high: 21, low: 20, close: 20 },
      ],
      2,
    );
    expect(series[0]!.value).toBeCloseTo((1 + 11) / 2);
  });

  it("gives nothing without enough bars", () => {
    expect(atrSeries(bars.slice(0, 13))).toEqual([]);
  });
});

describe("estimateTimeToTarget", () => {
  it("gives a fast and a slow case from the distance in ATRs", () => {
    const estimate = estimateTimeToTarget(bars, 100, 145)!;
    expect(estimate.atrMultiple).toBeCloseTo(3);
    expect(estimate.minBars).toBe(3);
    expect(estimate.maxBars).toBe(9);
    expect(estimate.maxSeconds).toBe(9 * FOUR_HOURS);
  });

  it("works for short targets and needs both prices", () => {
    expect(estimateTimeToTarget(bars, 100, 55)!.atrMultiple).toBeCloseTo(3);
    expect(estimateTimeToTarget(bars, 100, null)).toBeNull();
    expect(estimateTimeToTarget(bars, null, 145)).toBeNull();
    expect(estimateTimeToTarget(bars, 100, 100)).toBeNull();
  });
});

describe("formatDurationRange", () => {
  it("reads in plain units", () => {
    expect(formatDurationRange(2 * 86_400, 7 * 86_400)).toBe("2–7 days");
    expect(formatDurationRange(FOUR_HOURS, 3 * 86_400)).toBe("4 hours – 3 days");
    expect(formatDurationRange(60, 120)).toBe("1–2 minutes");
  });
});
