import { AlertCircle, CheckCircle2, Clock3, EyeOff, Sparkles, Trash2, X } from "lucide-react";
import { useMemo, useState } from "react";
import type { ReactNode } from "react";
import { Card } from "@/components/Card";
import {
  Drawer,
  DrawerBody,
  DrawerClose,
  DrawerContent,
  DrawerHeader,
  DrawerTitle,
} from "@/components/Drawer";
import { EmptyState } from "@/components/EmptyState";
import { FormInput } from "@/components/FormInput";
import { Page } from "@/components/Page";
import { Badge } from "@/components/reui/badge";
import { ListSkeleton } from "@/components/skeletons/list-skeleton";
import { Button } from "@/components/ui/button";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import {
  AI_SIGNAL_MARKETS,
  type AISignal,
  type AISignalConfidenceBucket,
  type AISignalDirection,
  type AISignalPerformance,
  type AISignalPerformanceGroup,
  type AISignalStatus,
} from "@/lib/api/aiSignals";
import { cn } from "@/lib/cn";
import { fmtDateTime, fmtMoney, fmtPct } from "@/lib/format";
import {
  useAISignalPerformance,
  useDeleteAISignal,
  useGenerateAISignal,
  useSaveAISignal,
} from "@/lib/hooks/useAiSignals";
import { intlLocale } from "@/lib/locale";
import { useUI } from "@/lib/ui";

const FILTERS: Array<{ key: AISignalStatus | "all"; label: string }> = [
  { key: "all", label: "All" },
  { key: "draft", label: "Draft" },
  { key: "active", label: "Active" },
  { key: "converted", label: "Converted" },
  { key: "missed", label: "Missed" },
  { key: "invalidated", label: "Invalidated" },
  { key: "expired", label: "Expired" },
];

export function AISignalsView({
  signals,
  loading,
  error,
}: {
  signals?: AISignal[];
  loading?: boolean;
  error?: boolean;
}) {
  const locale = intlLocale();
  const generate = useGenerateAISignal();
  const save = useSaveAISignal();
  const remove = useDeleteAISignal();
  const performance = useAISignalPerformance();
  const openTradeFromSetup = useUI((s) => s.openTradeFromSetup);
  const [filter, setFilter] = useState<AISignalStatus | "all">("all");
  const [selected, setSelected] = useState<AISignal | null>(null);
  const [symbol, setSymbol] = useState("");
  const [market, setMarket] = useState("forex");
  const [direction, setDirection] = useState<AISignalDirection>("");
  const [timeframe, setTimeframe] = useState("1h");
  const [context, setContext] = useState("");
  const items = signals ?? [];
  const counts = useMemo(() => {
    const base: Record<AISignalStatus | "all", number> = {
      all: items.length,
      draft: 0,
      active: 0,
      converted: 0,
      missed: 0,
      invalidated: 0,
      expired: 0,
    };
    for (const signal of items) base[signal.status] += 1;
    return base;
  }, [items]);
  const filtered = useMemo(
    () => (filter === "all" ? items : items.filter((signal) => signal.status === filter)),
    [filter, items],
  );
  const activeCount = counts.active;

  async function handleGenerate() {
    await generate.mutateAsync({
      symbol: symbol.trim().toUpperCase(),
      market,
      direction,
      timeframe: timeframe.trim(),
      context,
    });
    setContext("");
  }

  function useSignalInTrade(signal: AISignal) {
    openTradeFromSetup({
      signalId: signal.id,
      setupId: signal.setup_id,
      symbol: signal.symbol,
      side: signal.direction === "short" ? "short" : "long",
      target: signal.take_profit != null ? String(signal.take_profit) : undefined,
      stop: signal.stop_loss != null ? String(signal.stop_loss) : undefined,
      notes: [
        "AI Signal",
        signal.reasoning,
        signal.market_context ? `Market context: ${signal.market_context}` : "",
        signal.news_context ? `News context: ${signal.news_context}` : "",
        signal.economic_event_context ? `Economic event context: ${signal.economic_event_context}` : "",
        signal.invalidation ? `Invalidation: ${signal.invalidation}` : "",
      ]
        .filter(Boolean)
        .join("\n\n"),
    });
  }

  return (
    <Page className="gap-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0">
          <h1 className="text-lg font-semibold text-foreground">AI Signals</h1>
          <p className="mt-1 text-[13px] text-muted-foreground">
            Structured pre-trade ideas for review, tracking, and conversion into trades.
          </p>
        </div>
        <Badge variant="outline" className="w-fit">
          {activeCount} active
        </Badge>
      </div>

      <Card
        title="Generate Signal"
        description="Add the context you want the model to consider. The result is saved as a draft signal."
      >
        <div className="grid gap-3 p-4 sm:grid-cols-[1fr_160px_130px_120px]">
          <FormInput
            value={symbol}
            onChange={(e) => setSymbol(e.target.value)}
            placeholder="Symbol, e.g. XAUUSD"
            aria-label="Symbol"
          />
          <NativeSelect value={market} onChange={(e) => setMarket(e.target.value)} aria-label="Market">
            {AI_SIGNAL_MARKETS.map((option) => (
              <NativeSelectOption key={option.value} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
          <NativeSelect
            value={direction}
            onChange={(e) => setDirection(e.target.value as AISignalDirection)}
            aria-label="Direction"
          >
            <NativeSelectOption value="">Any direction</NativeSelectOption>
            <NativeSelectOption value="long">Long</NativeSelectOption>
            <NativeSelectOption value="short">Short</NativeSelectOption>
          </NativeSelect>
          <FormInput
            value={timeframe}
            onChange={(e) => setTimeframe(e.target.value)}
            placeholder="Timeframe"
            aria-label="Timeframe"
          />
          <textarea
            value={context}
            onChange={(e) => setContext(e.target.value)}
            placeholder="Setup notes, chart context, market structure, news, or event risk..."
            className="min-h-[96px] rounded-md border border-input bg-background px-3 py-2 text-[13px] text-foreground outline-none placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring sm:col-span-4"
          />
          <div className="flex justify-end sm:col-span-4">
            <Button
              type="button"
              onClick={() => void handleGenerate()}
              disabled={!symbol.trim() || generate.isPending}
            >
              <Sparkles size={14} />
              {generate.isPending ? "Generating..." : "Generate"}
            </Button>
          </div>
          {generate.isError ? (
            <p className="m-0 text-[12px] text-destructive sm:col-span-4">
              {generate.error instanceof Error ? generate.error.message : "Could not generate signal."}
            </p>
          ) : null}
        </div>
      </Card>

      <AISignalPerformancePanel
        performance={performance.data}
        loading={performance.isLoading}
        error={performance.isError}
        locale={locale}
      />

      <Card flush title="Signals" description="Review ideas before taking action. AI output is not financial advice.">
        <div className="flex flex-wrap gap-2 border-b border-border px-4 py-3">
          {FILTERS.map((item) => (
            <button
              key={item.key}
              type="button"
              onClick={() => setFilter(item.key)}
              className={cn(
                "rounded-full border px-3 py-1 text-[12px] font-semibold uppercase tracking-wide transition-colors",
                filter === item.key
                  ? "border-primary/45 bg-primary/15 text-primary"
                  : "border-border bg-muted/30 text-muted-foreground hover:text-foreground",
              )}
            >
              {item.label} <span className="ml-1 opacity-70">{counts[item.key]}</span>
            </button>
          ))}
        </div>
        {loading ? (
          <ListSkeleton rows={7} className="px-4 py-3" />
        ) : error ? (
          <EmptyState
            icon={<AlertCircle size={20} strokeWidth={1.75} />}
            title="Couldn't load AI signals"
            hint="Check the API server and try again."
          />
        ) : items.length === 0 ? (
          <EmptyState
            icon={<Sparkles size={20} strokeWidth={1.75} />}
            title="No signals yet"
            hint="Generate a signal above or save one manually through the API."
          />
        ) : filtered.length === 0 ? (
          <EmptyState
            icon={<Sparkles size={20} strokeWidth={1.75} />}
            title="No signals in this status"
            hint="Change the filter or generate a new signal."
          />
        ) : (
          <div className="divide-y divide-border">
            {filtered.map((signal) => (
              <SignalRow
                key={signal.id}
                signal={signal}
                locale={locale}
                busy={save.isPending || remove.isPending}
                onOpen={() => setSelected(signal)}
              />
            ))}
          </div>
        )}
      </Card>
      <SignalDetailDrawer
        signal={selected}
        locale={locale}
        busy={save.isPending || remove.isPending}
        onClose={() => setSelected(null)}
        onStatus={(signal, status) =>
          save.mutate(
            { id: signal.id, body: { ...signal, status } },
            { onSuccess: (updated) => setSelected(updated) },
          )
        }
        onDelete={(signal) => remove.mutate(signal.id, { onSuccess: () => setSelected(null) })}
        onUseTrade={(signal) => {
          useSignalInTrade(signal);
          setSelected(null);
        }}
      />
    </Page>
  );
}

function AISignalPerformancePanel({
  performance,
  loading,
  error,
  locale,
}: {
  performance?: AISignalPerformance;
  loading?: boolean;
  error?: boolean;
  locale: string;
}) {
  if (loading) {
    return (
      <Card title="Signal Performance" description="Calculating linked signal outcomes.">
        <ListSkeleton rows={3} className="p-4" />
      </Card>
    );
  }
  if (error || !performance) {
    return (
      <Card title="Signal Performance" description="Converted signals are measured against their linked trades.">
        <div className="p-4">
          <p className="m-0 text-[13px] text-destructive">Could not load AI signal performance.</p>
        </div>
      </Card>
    );
  }
  const primary = [
    { label: "Signals", value: String(performance.total_signals), hint: `${performance.active_signals} active` },
    {
      label: "Converted",
      value: String(performance.converted_signals),
      hint: performance.conversion_rate == null ? "No rate yet" : fmtPct(performance.conversion_rate / 100, locale),
    },
    {
      label: "Linked trades",
      value: String(performance.linked_closed_trades),
      hint: "Closed trades only",
    },
    {
      label: "Win rate",
      value: performance.win_rate == null ? "-" : fmtPct(performance.win_rate / 100, locale),
      hint: "Converted signals",
    },
    {
      label: "Net P&L",
      value: fmtMoney(performance.total_pnl, "USD", locale),
      hint: performance.average_pnl == null ? "No average yet" : `Avg ${fmtMoney(performance.average_pnl, "USD", locale)}`,
    },
    {
      label: "Net R",
      value: performance.total_r.toFixed(2),
      hint: performance.average_r == null ? "No R yet" : `Avg ${performance.average_r.toFixed(2)}R`,
    },
  ];

  return (
    <Card title="Signal Performance" description="Only converted signals with linked closed trades affect P&L and win-rate statistics.">
      <div className="grid gap-3 p-4 sm:grid-cols-2 xl:grid-cols-6">
        {primary.map((item) => (
          <div key={item.label} className="rounded-md border border-border bg-muted/25 p-3">
            <p className="m-0 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
              {item.label}
            </p>
            <p className="mt-1 text-lg font-semibold text-foreground">{item.value}</p>
            <p className="mt-1 text-[11px] text-muted-foreground">{item.hint}</p>
          </div>
        ))}
      </div>
      <div className="grid gap-4 border-t border-border p-4 xl:grid-cols-3">
        <PerformanceGroups title="By Market" groups={performance.by_market} locale={locale} />
        <PerformanceGroups title="By Direction" groups={performance.by_direction} locale={locale} />
        <ConfidenceCalibration buckets={performance.confidence_calibration} locale={locale} />
      </div>
      {(performance.best_trade || performance.worst_trade) && (
        <div className="grid gap-3 border-t border-border p-4 sm:grid-cols-2">
          {performance.best_trade ? (
            <TradeOutcomeCard
              label="Best linked trade"
              symbol={performance.best_trade.symbol}
              pnl={performance.best_trade.pnl}
              r={performance.best_trade.r}
              locale={locale}
              positive
            />
          ) : null}
          {performance.worst_trade ? (
            <TradeOutcomeCard
              label="Worst linked trade"
              symbol={performance.worst_trade.symbol}
              pnl={performance.worst_trade.pnl}
              r={performance.worst_trade.r}
              locale={locale}
            />
          ) : null}
        </div>
      )}
    </Card>
  );
}

function PerformanceGroups({
  title,
  groups,
  locale,
}: {
  title: string;
  groups: AISignalPerformanceGroup[];
  locale: string;
}) {
  const rows = groups.slice(0, 4);
  return (
    <section className="min-w-0">
      <h2 className="m-0 text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">{title}</h2>
      <div className="mt-2 divide-y divide-border rounded-md border border-border">
        {rows.length === 0 ? (
          <p className="m-0 p-3 text-[12px] text-muted-foreground">No data yet.</p>
        ) : (
          rows.map((group) => (
            <div key={group.key} className="grid grid-cols-[1fr_auto] gap-2 p-3 text-[12px]">
              <span className="min-w-0 truncate font-medium text-foreground">{group.key}</span>
              <span className={cn("font-semibold", group.total_pnl >= 0 ? "text-emerald-400" : "text-red-400")}>
                {fmtMoney(group.total_pnl, "USD", locale)}
              </span>
              <span className="text-muted-foreground">
                {group.trades} trades · {group.win_rate == null ? "-" : fmtPct(group.win_rate / 100, locale)}
              </span>
              <span className="text-right text-muted-foreground">
                {group.average_r == null ? "-" : `${group.average_r.toFixed(2)}R avg`}
              </span>
            </div>
          ))
        )}
      </div>
    </section>
  );
}

function ConfidenceCalibration({
  buckets,
  locale,
}: {
  buckets: AISignalConfidenceBucket[];
  locale: string;
}) {
  const rows = buckets.slice(0, 4);
  return (
    <section className="min-w-0">
      <h2 className="m-0 text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">
        Confidence Calibration
      </h2>
      <div className="mt-2 divide-y divide-border rounded-md border border-border">
        {rows.length === 0 ? (
          <p className="m-0 p-3 text-[12px] text-muted-foreground">No confidence buckets yet.</p>
        ) : (
          rows.map((bucket) => (
            <div key={bucket.label} className="grid grid-cols-[1fr_auto] gap-2 p-3 text-[12px]">
              <span className="min-w-0 truncate font-medium text-foreground">{bucket.label}</span>
              <span>{bucket.win_rate == null ? "-" : fmtPct(bucket.win_rate / 100, locale)}</span>
              <span className="text-muted-foreground">{bucket.trades} linked trades</span>
              <span className="text-right text-muted-foreground">
                {bucket.average_pnl == null ? "-" : fmtMoney(bucket.average_pnl, "USD", locale)}
              </span>
            </div>
          ))
        )}
      </div>
    </section>
  );
}

function TradeOutcomeCard({
  label,
  symbol,
  pnl,
  r,
  locale,
  positive = false,
}: {
  label: string;
  symbol: string;
  pnl: number;
  r?: number;
  locale: string;
  positive?: boolean;
}) {
  return (
    <div className="rounded-md border border-border bg-muted/25 p-3">
      <p className="m-0 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">{label}</p>
      <div className="mt-2 flex items-center justify-between gap-3">
        <span className="font-semibold text-foreground">{symbol}</span>
        <span className={cn("font-semibold", positive || pnl >= 0 ? "text-emerald-400" : "text-red-400")}>
          {fmtMoney(pnl, "USD", locale)}
        </span>
      </div>
      <p className="mt-1 text-[12px] text-muted-foreground">{r == null ? "No R recorded" : `${r.toFixed(2)}R`}</p>
    </div>
  );
}

function SignalRow({
  signal,
  locale,
  busy,
  onOpen,
}: {
  signal: AISignal;
  locale: string;
  busy: boolean;
  onOpen: () => void;
}) {
  const tone = signal.direction === "short" ? "text-red-400" : "text-emerald-400";
  return (
    <button
      type="button"
      onClick={onOpen}
      disabled={busy}
      className="grid w-full gap-3 px-4 py-3 text-left transition-colors hover:bg-accent disabled:cursor-wait lg:grid-cols-[minmax(0,1fr)_auto]"
    >
      <div className="min-w-0">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-[13px] font-semibold text-foreground">{signal.symbol}</span>
          <span className={cn("text-[12px] font-semibold uppercase", tone)}>
            {signal.direction || "Direction pending"}
          </span>
          <Badge variant={statusVariant(signal.status)}>{signal.status}</Badge>
          {signal.confidence_label ? <Badge variant="secondary">{signal.confidence_label}</Badge> : null}
        </div>
        <div className="mt-1 flex flex-wrap gap-x-4 gap-y-1 text-[12px] text-muted-foreground">
          <span>{signal.market || "Market pending"}</span>
          <span>{signal.timeframe || "Timeframe pending"}</span>
          {signal.risk_reward != null ? <span>R:R {signal.risk_reward.toFixed(2)}</span> : null}
          <span>{fmtDateTime(signal.created_at, locale)}</span>
        </div>
        {signal.reasoning ? (
          <p className="mt-2 line-clamp-2 text-[12px] leading-5 text-muted-foreground">
            {signal.reasoning}
          </p>
        ) : null}
        <div className="mt-2 flex flex-wrap gap-3 text-[12px] text-muted-foreground">
          {signal.entry_price != null ? <span>Entry {signal.entry_price}</span> : null}
          {signal.stop_loss != null ? <span>SL {signal.stop_loss}</span> : null}
          {signal.take_profit != null ? <span>TP {signal.take_profit}</span> : null}
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-2 text-[12px] text-muted-foreground lg:justify-end">
        {signal.expires_at ? <span>Expires {fmtDateTime(signal.expires_at, locale)}</span> : null}
        <span>Open details</span>
      </div>
    </button>
  );
}

function SignalDetailDrawer({
  signal,
  locale,
  busy,
  onClose,
  onStatus,
  onDelete,
  onUseTrade,
}: {
  signal: AISignal | null;
  locale: string;
  busy: boolean;
  onClose: () => void;
  onStatus: (signal: AISignal, status: AISignalStatus) => void;
  onDelete: (signal: AISignal) => void;
  onUseTrade: (signal: AISignal) => void;
}) {
  if (!signal) return null;
  const canConvert = signal.direction === "long" || signal.direction === "short";
  return (
    <Drawer open={Boolean(signal)} onOpenChange={(open) => !open && onClose()} modal>
      <DrawerContent>
        <DrawerHeader>
          <DrawerTitle>{signal.symbol}</DrawerTitle>
          <DrawerClose render={<Button type="button" variant="ghost" size="icon" />}>
            <X size={16} />
          </DrawerClose>
        </DrawerHeader>
        <DrawerBody>
          <div className="flex flex-wrap gap-2">
            <Badge variant={signal.direction === "short" ? "destructive-light" : "success-light"}>
              {signal.direction || "Direction pending"}
            </Badge>
            <Badge variant={statusVariant(signal.status)}>{signal.status}</Badge>
            {signal.confidence_label ? <Badge variant="secondary">{signal.confidence_label}</Badge> : null}
          </div>

          <div className="grid grid-cols-2 gap-2">
            <MetaBox label="Market" value={signal.market || "-"} />
            <MetaBox label="Timeframe" value={signal.timeframe || "-"} />
            <MetaBox label="Created" value={fmtDateTime(signal.created_at, locale)} />
            <MetaBox label="Expires" value={signal.expires_at ? fmtDateTime(signal.expires_at, locale) : "-"} />
          </div>

          <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
            <MetaBox label="Entry" value={formatMaybeNumber(signal.entry_price)} />
            <MetaBox label="Stop" value={formatMaybeNumber(signal.stop_loss)} />
            <MetaBox label="Target" value={formatMaybeNumber(signal.take_profit)} />
            <MetaBox label="R:R" value={formatMaybeNumber(signal.risk_reward)} />
          </div>

          <TextBlock title="Reasoning">{signal.reasoning || "No reasoning saved."}</TextBlock>
          <TextBlock title="Market Context">{signal.market_context || "No market context saved."}</TextBlock>
          <TextBlock title="News Risk">{signal.news_context || "No news context saved."}</TextBlock>
          <TextBlock title="Economic Event Risk">
            {signal.economic_event_context || "No economic event context saved."}
          </TextBlock>
          <TextBlock title="Invalidation">{signal.invalidation || "No invalidation saved."}</TextBlock>

          <div className="grid gap-2">
            <NativeSelect
              size="sm"
              value={signal.status}
              onChange={(e) => onStatus(signal, e.target.value as AISignalStatus)}
              disabled={busy}
              aria-label={`Status for ${signal.symbol}`}
              className="h-9 text-[12px]"
            >
              <NativeSelectOption value="draft">Draft</NativeSelectOption>
              <NativeSelectOption value="active">Active</NativeSelectOption>
              <NativeSelectOption value="invalidated">Invalidated</NativeSelectOption>
              <NativeSelectOption value="missed">Missed</NativeSelectOption>
              <NativeSelectOption value="expired">Expired</NativeSelectOption>
              <NativeSelectOption value="converted">Converted</NativeSelectOption>
            </NativeSelect>
            <div className="grid grid-cols-2 gap-2">
              <Button type="button" variant="outline" onClick={() => onStatus(signal, "active")} disabled={busy}>
                <Clock3 size={14} />
                Active
              </Button>
              <Button type="button" variant="outline" onClick={() => onStatus(signal, "missed")} disabled={busy}>
                <EyeOff size={14} />
                Missed
              </Button>
              <Button
                type="button"
                variant="destructive-outline"
                onClick={() => onStatus(signal, "invalidated")}
                disabled={busy}
              >
                <AlertCircle size={14} />
                Invalidated
              </Button>
              <Button type="button" variant="outline" onClick={() => onStatus(signal, "expired")} disabled={busy}>
                Expired
              </Button>
            </div>
            <Button type="button" onClick={() => onUseTrade(signal)} disabled={!canConvert || busy}>
              <CheckCircle2 size={14} />
              Convert to Trade
            </Button>
            {signal.converted_trade_id ? (
              <p className="m-0 text-[12px] text-muted-foreground">
                Linked trade: <span className="font-mono">{signal.converted_trade_id}</span>
              </p>
            ) : null}
            <Button type="button" variant="ghost" onClick={() => onDelete(signal)} disabled={busy}>
              <Trash2 size={14} />
              Delete Signal
            </Button>
          </div>
        </DrawerBody>
      </DrawerContent>
    </Drawer>
  );
}

function MetaBox({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-md border border-border bg-muted/30 p-3">
      <div className="text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
        {label}
      </div>
      <div className="mt-1 text-sm text-foreground">{value}</div>
    </div>
  );
}

function TextBlock({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section>
      <p className="m-0 text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">
        {title}
      </p>
      <p className="mt-2 whitespace-pre-wrap text-sm leading-6 text-foreground">{children}</p>
    </section>
  );
}

function formatMaybeNumber(value?: number) {
  return value == null ? "-" : String(value);
}

function statusVariant(status: AISignalStatus) {
  if (status === "active" || status === "converted") return "success-light";
  if (status === "draft") return "warning-light";
  if (status === "invalidated") return "destructive-light";
  return "outline";
}
