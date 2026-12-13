import { describe, expect, test } from "vite-plus/test";
import { rayEnd } from "./rayGeometry";

describe("rayEnd", () => {
  test("extends past the second point in the same direction", () => {
    const end = rayEnd({ x: 0, y: 0 }, { x: 3, y: 4 });
    expect(end.x).toBeCloseTo(12_000);
    expect(end.y).toBeCloseTo(16_000);
  });

  test("goes left when drawn right to left", () => {
    expect(rayEnd({ x: 10, y: 0 }, { x: 0, y: 0 }).x).toBeLessThan(0);
  });

  test("two identical points stay put", () => {
    expect(rayEnd({ x: 5, y: 5 }, { x: 5, y: 5 })).toEqual({ x: 5, y: 5 });
  });
});
