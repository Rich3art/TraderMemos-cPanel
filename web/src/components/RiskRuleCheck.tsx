import { CircleAlert, CircleCheck, CircleDashed } from "lucide-react";
import { cn } from "@/lib/cn";
import { fmtMoney } from "@/lib/format";
import type { RiskCheck } from "@/lib/riskCheck";

const TITLES = {
  within: "Within your risk rules",
  breach: "Breaks your risk rules",
  unchecked: "Risk not checked",
} as const;

export function RiskRuleCheck({
  check,
  currency,
  locale,
}: {
  check: RiskCheck;
  currency: string;
  locale: string;
}) {
  const Icon =
    check.status === "within" ? CircleCheck : check.status === "breach" ? CircleAlert : CircleDashed;
  const value = (key: string, n: number | null) =>
    n == null
      ? "—"
      : key === "account_risk_pct"
        ? `${n.toFixed(2)}%`
        : fmtMoney(n, currency, locale);
  return (
    <div
      role="status"
      aria-label="Risk rule check"
      data-status={check.status}
      className={cn(
        "rounded-lg p-3",
        check.status === "within" && "bg-profit/10",
        check.status === "breach" && "bg-destructive/10",
        check.status === "unchecked" && "bg-muted/60",
      )}
    >
      <div
        className={cn(
          "flex flex-wrap items-center justify-between gap-2 text-[13px] font-semibold",
          check.status === "within" && "text-profit",
          check.status === "breach" && "text-destructive",
        )}
      >
        <span className="flex items-center gap-2">
          <Icon size={15} strokeWidth={2} aria-hidden />
          {TITLES[check.status]}
        </span>
        {check.riskPercent != null ? (
          <span className="tabular-nums">
            Risk {check.riskPercent.toFixed(2)}% · {value("money", check.riskAmount)}
          </span>
        ) : null}
      </div>
      {check.rules.length > 0 ? (
        <ul className="mt-2 flex flex-col gap-1 text-[11px] text-muted-foreground">
          {check.rules.map((rule) => (
            <li key={rule.key} className="flex justify-between gap-3 tabular-nums">
              <span>{rule.label}</span>
              <span className={cn(rule.ok === false && "font-semibold text-destructive")}>
                {value(rule.key, rule.actual)} of {value(rule.key, rule.limit)}
              </span>
            </li>
          ))}
        </ul>
      ) : null}
      {check.reason ? (
        <p className="m-0 mt-1.5 text-[11px] text-muted-foreground">{check.reason}</p>
      ) : null}
    </div>
  );
}
