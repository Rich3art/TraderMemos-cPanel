import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vite-plus/test";
import type { TradeDetail } from "@/lib/api/types";
import { TradeExcursionChart } from "./TradeExcursionChart";

const useMarketBarsMock = vi.fn<(...args: unknown[]) => unknown>(() => ({
  data: { bars: [] },
  isLoading: false,
  isError: false,
  error: null,
}));

vi.mock("../lib/hooks/useMarketBars", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../lib/hooks/useMarketBars")>();
  return {
    ...actual,
    useMarketBars: (...args: unknown[]) => useMarketBarsMock(...args),
  };
});

const trade = {
  id: "t1",
  symbol: "AAPL",
  instrument_type: "stock",
  status: "closed",
  opened_at: "2026-09-01T10:00:00.000Z",
  closed_at: "2026-09-01T12:00:00.000Z",
  pnl_currency: "USD",
  fills: [],
} as unknown as TradeDetail;

describe("TradeExcursionChart manual loading", () => {
  it("does not fetch market bars until the excursion chart is loaded", async () => {
    render(<TradeExcursionChart trade={trade} />);

    expect(screen.getByText("Excursion chart")).toBeInTheDocument();
    let call = useMarketBarsMock.mock.calls.at(-1)?.[0] as { enabled: boolean; symbol?: string };
    expect(call.enabled).toBe(false);

    await userEvent.click(screen.getByRole("button", { name: /load excursion chart/i }));
    call = useMarketBarsMock.mock.calls.at(-1)?.[0] as { enabled: boolean; symbol: string };
    expect(call.symbol).toBe("AAPL");
    expect(call.enabled).toBe(true);
  });
});
