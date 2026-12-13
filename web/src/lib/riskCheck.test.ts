import { describe, expect, test } from "vite-plus/test";
import { checkTradeRisk, type RiskCheckInput } from "./riskCheck";

const base: RiskCheckInput = {
  side: "long",
  accountBalance: 10_000,
  entryPrice: 100,
  quantity: 30,
  stopPrice: 90,
  multiplier: 1,
  rules: { default_account_risk_pct: 3 } as RiskCheckInput["rules"],
};

describe("checkTradeRisk", () => {
  test("risk exactly at the limit is within the rule", () => {
    const c = checkTradeRisk(base);
    expect(c.riskAmount).toBe(300);
    expect(c.riskPercent).toBe(3);
    expect(c.status).toBe("within");
  });

  test("risk over the limit is a breach", () => {
    expect(checkTradeRisk({ ...base, quantity: 31 }).status).toBe("breach");
  });

  test("short trades measure the stop above entry", () => {
    const c = checkTradeRisk({ ...base, side: "short", stopPrice: 105 });
    expect(c.riskAmount).toBe(150);
    expect(c.status).toBe("within");
  });

  test("no stop means no verdict", () => {
    const c = checkTradeRisk({ ...base, stopPrice: null });
    expect(c.status).toBe("unchecked");
    expect(c.reason).toMatch(/stop/i);
  });

  test("a money limit breaches even when the percent is fine", () => {
    const rules = { default_account_risk_pct: 5, max_risk_per_trade: 200 } as RiskCheckInput["rules"];
    expect(checkTradeRisk({ ...base, rules }).status).toBe("breach");
  });

  test("no saved rule gives no verdict but still the percent", () => {
    const c = checkTradeRisk({ ...base, rules: null });
    expect(c.status).toBe("unchecked");
    expect(c.riskPercent).toBe(3);
  });
});
