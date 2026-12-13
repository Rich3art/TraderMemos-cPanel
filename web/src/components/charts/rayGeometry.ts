/** Far end for a ray that starts at `from` and runs through `to` to beyond the chart. */
export function rayEnd(from: { x: number; y: number }, to: { x: number; y: number }) {
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  const length = Math.hypot(dx, dy);
  if (length === 0) return to;
  // Comfortably past any viewport; the chart container clips the rest.
  const reach = 20_000;
  return { x: from.x + (dx / length) * reach, y: from.y + (dy / length) * reach };
}
