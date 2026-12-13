import type { RiskRules } from "@/lib/api/settings";
import { calculatePositionSizing } from "@/lib/positionSizing";

export interface RiskCheckInput {
  side: "long" | "short";
  accountBalance: number | null;
  entryPrice: number | null;
  quantity: number | null;
  stopPrice: number | null;
  multiplier: number;
  tickSize?: number | null;
  tickValue?: number | null;
  rules: RiskRules | null | undefined;
}

export interface RiskRuleResult {
  key: "account_risk_pct" | "risk_per_trade" | "open_risk";
  label: string;
  /** Percent for account_risk_pct, account money otherwise. */
  limit: number;
  actual: number | null;
  ok: boolean | null;
}

export interface RiskCheck {
  status: "within" | "breach" | "unchecked";
  riskAmount: number | null;
  riskPercent: number | null;
  rules: RiskRuleResult[];
  /** Why there is no verdict, when status is "unchecked". */
  reason: string;
}

/** Checks one new trade against the saved per-trade risk rules. */
export function checkTradeRisk(input: RiskCheckInput): RiskCheck {
  const sizing = calculatePositionSizing({
    mode: "units",
    side: input.side,
    accountBalance: input.accountBalance,
    entryPrice: input.entryPrice,
    stopPrice: input.stopPrice,
    takeProfitPrice: null,
    units: input.quantity,
    riskPercent: null,
    riskAmount: null,
    marginAmount: null,
    marginPercent: null,
    multiplier: input.multiplier,
    tickSize: input.tickSize,
    tickValue: input.tickValue,
  });
  const riskAmount = sizing.monetaryRisk;
  const riskPercent = sizing.riskPercent;

  const results: RiskRuleResult[] = [];
  const add = (
    key: RiskRuleResult["key"],
    label: string,
    limit: number | null | undefined,
    actual: number | null,
  ) => {
    if (limit == null || !(limit > 0)) return;
    // A hair of tolerance so sizing exactly to the limit does not read as over it.
    results.push({ key, label, limit, actual, ok: actual == null ? null : actual <= limit + 1e-9 });
  };
  add("account_risk_pct", "Account risk per trade", input.rules?.default_account_risk_pct, riskPercent);
  add("risk_per_trade", "Max risk per trade", input.rules?.max_risk_per_trade, riskAmount);
  add("open_risk", "Max open risk (this trade alone)", input.rules?.max_open_risk, riskAmount);

  let reason = "";
  if (input.entryPrice == null || input.quantity == null) reason = "Enter a quantity and price.";
  else if (input.stopPrice == null) reason = "Add a stop to work out the risk.";
  else if (riskAmount == null)
    reason =
      input.side === "long"
        ? "The stop must be below the entry price."
        : "The stop must be above the entry price.";
  else if (results.length === 0) reason = "No risk rule is saved. Set one in Settings, Rules.";
  else if (results.some((r) => r.ok == null)) reason = "Account value is unavailable.";

  const status = results.some((r) => r.ok === false) ? "breach" : reason ? "unchecked" : "within";
  return { status, riskAmount, riskPercent, rules: results, reason };
}
