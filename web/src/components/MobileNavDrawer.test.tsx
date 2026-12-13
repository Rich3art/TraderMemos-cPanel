import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { beforeEach, describe, expect, it, vi } from "vite-plus/test";
import { useFilters } from "@/lib/filters";
import { useUI } from "@/lib/ui";
import { MobileNavDrawer } from "./MobileNavDrawer";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, to, ...props }: { children: ReactNode; to: string }) => (
    <a href={to} {...props}>
      {children}
    </a>
  ),
  useRouterState: () => "/home",
}));

vi.mock("@/i18n", () => ({
  useLocale: () => ({ locale: "en" }),
}));

vi.mock("@/lib/auth", () => ({
  useAuth: (sel: (s: { signOut: () => void }) => unknown) =>
    sel({ signOut: vi.fn<(...args: any[]) => any>() }),
}));

vi.mock("@/lib/hooks/useAccounts", () => ({
  useAccounts: () => ({
    data: [
      { id: "a1", name: "Live", base_currency: "USD" },
      { id: "a2", name: "Paper", base_currency: "USD" },
      { id: "a3", name: "Euro", base_currency: "EUR" },
    ],
    isLoading: false,
  }),
}));

vi.mock("@/lib/hooks/useMe", () => ({
  useMe: () => ({ data: { role: "admin", permissions: ["*"] } }),
}));

vi.mock("./DateRangePicker", () => ({
  DateRangePicker: () => <button type="button">Date range</button>,
}));

vi.mock("./HeaderBar", () => ({
  DisplayCurrencySelect: () => <button type="button">Display currency</button>,
}));

vi.mock("./ToolsPopover", () => ({
  ToolsPopover: () => <button type="button">Tools</button>,
}));

describe("MobileNavDrawer", () => {
  beforeEach(() => {
    useFilters.getState().reset();
    useUI.setState({ mobileNavOpen: true });
  });

  it("switches directly from one account to another on mobile", async () => {
    const user = userEvent.setup();
    useFilters.getState().setAccounts(["a1"]);

    render(<MobileNavDrawer />);

    await user.click(screen.getByRole("button", { name: "Paper" }));

    expect(useFilters.getState().accountIds).toEqual(["a2"]);
  });

  it("clears the scope from the All accounts row on mobile", async () => {
    const user = userEvent.setup();
    useFilters.getState().setAccounts(["a1", "a2"]);

    render(<MobileNavDrawer />);

    await user.click(screen.getByRole("button", { name: "All accounts" }));

    expect(useFilters.getState().accountIds).toBeUndefined();
  });
});
