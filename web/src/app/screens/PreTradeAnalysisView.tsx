import { CheckCircle2, Clock3, EyeOff, Plus, Target, X } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";
import { useNavigate } from "@tanstack/react-router";
import { Card } from "@/components/Card";
import { EmptyState } from "@/components/EmptyState";
import { Page } from "@/components/Page";
import { Badge } from "@/components/reui/badge";
import { ListSkeleton } from "@/components/skeletons/list-skeleton";
import { Button } from "@/components/ui/button";
import {
  Drawer,
  DrawerBody,
  DrawerClose,
  DrawerContent,
  DrawerHeader,
  DrawerTitle,
} from "@/components/Drawer";
import { cn } from "@/lib/cn";
import type { TradeIdea, TradeIdeaStatus } from "@/lib/api/tradeIdeas";
import { useAccounts } from "@/lib/hooks/useAccounts";
import { useSetups } from "@/lib/hooks/useSetups";
import { useUpdateTradeIdea } from "@/lib/hooks/useTradeIdeas";
import { fmtDateTime } from "@/lib/format";
import { intlLocale } from "@/lib/locale";
import { useUI } from "@/lib/ui";

const FILTERS: Array<{ key: TradeIdeaStatus | "all"; label: string }> = [
  { key: "all", label: "All" },
  { key: "pending", label: "Pending" },
  { key: "entered", label: "Entered" },
  { key: "missed", label: "Missed" },
  { key: "invalid", label: "Invalid" },
];

export function PreTradeAnalysisView({
  ideas,
  loading,
  error,
}: {
  ideas: TradeIdea[];
  loading?: boolean;
  error?: boolean;
}) {
  const [filter, setFilter] = useState<TradeIdeaStatus | "all">("all");
  const [selected, setSelected] = useState<TradeIdea | null>(null);
  const openModal = useUI((s) => s.openModal);
  const accountsQ = useAccounts();
  const setupsQ = useSetups();
  const accountNames = useMemo(
    () => new Map((accountsQ.data ?? []).map((account) => [account.id, account.name])),
    [accountsQ.data],
  );
  const setupNames = useMemo(
    () => new Map((setupsQ.data ?? []).map((setup) => [setup.id, setup.name])),
    [setupsQ.data],
  );
  const normalizedIdeas = useMemo(
    () => ideas.map((idea) => ({ ...idea, status: normalizeIdeaStatus(idea.status) })),
    [ideas],
  );
  const filtered = useMemo(
    () => (filter === "all" ? normalizedIdeas : normalizedIdeas.filter((idea) => idea.status === filter)),
    [filter, normalizedIdeas],
  );
  const counts = useMemo(() => {
    const base = { all: normalizedIdeas.length, pending: 0, entered: 0, missed: 0, invalid: 0 };
    for (const idea of normalizedIdeas) base[idea.status] += 1;
    return base;
  }, [normalizedIdeas]);
  const entered = counts.entered;
  const hitRate = normalizedIdeas.length > 0 ? Math.round((entered / normalizedIdeas.length) * 100) : 0;

  return (
    <Page className="gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <p className="text-[11px] font-semibold uppercase tracking-[0.24em] text-muted-foreground">
            Good afternoon
          </p>
          <h1 className="mt-1 text-xl font-semibold text-foreground">Pre-Trade Analysis</h1>
          <p className="mt-1 text-[13px] text-muted-foreground">
            Plan your setup. Track your discipline.
          </p>
        </div>
        <Button type="button" onClick={() => openModal("new-creator")}>
          <Plus size={14} />
          New Creator
        </Button>
      </div>

      <Card className="border-primary/25 bg-primary/5">
        <p className="m-0 max-w-4xl text-sm text-foreground">
          Build each idea before entry, then mark it entered, missed, or invalid from the side panel.
        </p>
      </Card>

      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard label="Hit rate" value={`${hitRate}%`} icon={<Target size={15} />} active />
        <StatCard label="Entered" value={String(counts.entered)} hint={`${counts.all} tracked`} icon={<CheckCircle2 size={15} />} />
        <StatCard label="Missed" value={String(counts.missed)} icon={<EyeOff size={15} />} />
        <StatCard label="Pending" value={String(counts.pending)} icon={<Clock3 size={15} />} warning />
      </div>

      <div className="flex flex-wrap gap-2">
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

      <Card flush>
        {loading ? (
          <ListSkeleton rows={7} className="px-4 py-3" />
        ) : error ? (
          <EmptyState title="Couldn't load pre-trade analysis" hint="Check the API server and try again." />
        ) : filtered.length === 0 ? (
          <EmptyState title="No ideas here yet" hint="Create a new idea or save symbols in Session Plan." />
        ) : (
          <div className="divide-y divide-border">
            {filtered.map((idea) => (
              <button
                key={idea.id}
                type="button"
                onClick={() => setSelected(idea)}
                className={cn(
                  "m-3 grid w-[calc(100%-1.5rem)] gap-3 rounded-lg border px-4 py-3 text-left transition-colors hover:bg-accent sm:grid-cols-[auto_1fr_auto]",
                  idea.status === "pending" && "border-warning/35 bg-warning/5",
                  idea.status === "entered" && "border-success/30 bg-success/5",
                  idea.status === "missed" && "border-border bg-muted/20",
                  idea.status === "invalid" && "border-destructive/30 bg-destructive/5",
                )}
              >
                <div className="flex items-center gap-2">
                  <Badge variant={directionVariant(idea.direction)}>
                    {idea.direction === "unknown" ? "?" : idea.direction === "short" ? "Sell" : "Buy"}
                  </Badge>
                  <Badge variant={statusVariant(idea.status)}>{idea.status}</Badge>
                </div>
                <div className="min-w-0">
                  <div className="font-semibold text-foreground">{idea.title || idea.symbol}</div>
                  <p className="mt-1 line-clamp-2 text-[12px] leading-5 text-muted-foreground">
                    {idea.description || stripHtml(idea.body) || "No notes yet."}
                  </p>
                  <div className="mt-2 flex flex-wrap gap-2 text-[11px] uppercase tracking-wide text-muted-foreground">
                    {idea.symbol ? <span>{idea.symbol}</span> : null}
                    {idea.market ? <span>{marketLabel(idea.market)}</span> : null}
                    {idea.session ? <span>{idea.session}</span> : null}
                    {idea.timeframe ? <span>{idea.timeframe}</span> : null}
                    {idea.account_id ? <span>{accountNames.get(idea.account_id) ?? "Account"}</span> : null}
                    {idea.setup_id ? <span>{setupNames.get(idea.setup_id) ?? "Setup"}</span> : null}
                    {idea.planned_for ? <span>Planned {idea.planned_for}</span> : null}
                  </div>
                </div>
                <span className="text-[11px] text-muted-foreground">
                  {fmtDateTime(idea.created_at, intlLocale())}
                </span>
              </button>
            ))}
          </div>
        )}
      </Card>

      <IdeaDetailDrawer
        idea={selected}
        accountName={selected?.account_id ? accountNames.get(selected.account_id) : undefined}
        setupName={selected?.setup_id ? setupNames.get(selected.setup_id) : undefined}
        onResolved={(status) => setFilter(status)}
        onClose={() => setSelected(null)}
      />
    </Page>
  );
}

function StatCard({
  label,
  value,
  hint,
  icon,
  active,
  warning,
}: {
  label: string;
  value: string;
  hint?: string;
  icon: ReactNode;
  active?: boolean;
  warning?: boolean;
}) {
  return (
    <Card
      className={cn(
        "min-h-[5.5rem]",
        active && "border-primary/40 bg-primary/5",
        warning && "border-warning/35 bg-warning/5",
      )}
    >
      <div className="flex items-center gap-2 text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">
        {icon}
        {label}
      </div>
      <div className="mt-2 text-2xl font-semibold text-foreground">{value}</div>
      {hint ? <div className="mt-1 text-[11px] text-muted-foreground">{hint}</div> : null}
    </Card>
  );
}

function IdeaDetailDrawer({
  idea,
  accountName,
  setupName,
  onResolved,
  onClose,
}: {
  idea: TradeIdea | null;
  accountName?: string;
  setupName?: string;
  onResolved?: (status: "missed" | "invalid") => void;
  onClose: () => void;
}) {
  const update = useUpdateTradeIdea();
  const openTradeFromSetup = useUI((s) => s.openTradeFromSetup);
  const navigate = useNavigate();
  const [resolutionStatus, setResolutionStatus] = useState<"missed" | "invalid" | null>(null);
  const [resolutionReason, setResolutionReason] = useState("");

  useEffect(() => {
    setResolutionStatus(null);
    setResolutionReason("");
  }, [idea?.id]);

  if (!idea) return null;

  const patchStatus = (status: "missed" | "invalid", reason?: string) => {
    update.mutate(
      {
        id: idea.id,
        body: {
          ...idea,
          status,
          body: appendResolutionNote(idea.body, status, reason || ""),
        },
      },
      {
        onSuccess: () => {
          setResolutionStatus(null);
          setResolutionReason("");
          onResolved?.(status);
          onClose();
        },
      },
    );
  };

  const markEntered = () => {
    openTradeFromSetup({
      ideaId: idea.id,
      symbol: idea.symbol,
      side: idea.direction === "unknown" ? undefined : idea.direction,
      setupId: idea.setup_id || undefined,
      notes: stripHtml(idea.body) || idea.description,
    });
    onClose();
  };

  return (
    <Drawer open={Boolean(idea)} onOpenChange={(open) => !open && onClose()} modal>
      <DrawerContent>
        <DrawerHeader>
          <DrawerTitle>{idea.title || idea.symbol}</DrawerTitle>
          <DrawerClose render={<Button type="button" variant="ghost" size="icon" />}>
            <X size={16} />
          </DrawerClose>
        </DrawerHeader>
        <DrawerBody>
          <div className="flex flex-wrap gap-2">
            <Badge variant={directionVariant(idea.direction)}>
              {idea.direction === "unknown" ? "?" : idea.direction}
            </Badge>
            <Badge variant={statusVariant(idea.status)}>{idea.status}</Badge>
          </div>
          <section>
            <p className="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">
              Notes
            </p>
            <p className="mt-2 whitespace-pre-wrap text-sm leading-6 text-foreground">
              {stripHtml(idea.body) || idea.description || "No notes yet."}
            </p>
          </section>
          <div className="grid grid-cols-2 gap-2">
            <MetaBox label="Market" value={idea.market ? marketLabel(idea.market) : "-"} />
            <MetaBox label="Session" value={idea.session || "-"} />
            <MetaBox label="Timeframe" value={idea.timeframe || "-"} />
            <MetaBox label="Planned" value={idea.planned_for || "-"} />
            <MetaBox label="Account" value={accountName || (idea.account_id ? "Linked account" : "-")} />
            <MetaBox label="Setup" value={setupName || (idea.setup_id ? "Linked setup" : "-")} />
            <MetaBox label="Created" value={fmtDateTime(idea.created_at, intlLocale())} />
          </div>
          {idea.status === "entered" ? (
            <Button
              type="button"
              className="w-full"
              variant="soft"
              disabled={!idea.converted_trade_id}
              onClick={() => {
                if (idea.converted_trade_id) {
                  void navigate({ to: "/trades/$id", params: { id: idea.converted_trade_id } });
                }
              }}
            >
              View linked trade
            </Button>
          ) : idea.status === "missed" || idea.status === "invalid" ? (
            <section className="rounded-md border border-border bg-muted/20 p-3">
              <p className="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">
                {idea.status === "missed" ? "Missed review" : "Invalid review"}
              </p>
              <p className="mt-2 text-sm leading-6 text-foreground">
                This idea has been marked {idea.status}. The saved reason is included in the notes above for later review.
              </p>
            </section>
          ) : (
            <div className="grid gap-2">
              <Button type="button" onClick={markEntered} disabled={update.isPending}>
                Mark as entered
              </Button>
              {resolutionStatus ? (
                <div className="rounded-md border border-border bg-muted/30 p-3">
                  <label className="text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">
                    {resolutionStatus === "missed" ? "Why was this missed?" : "Why is this invalid?"}
                  </label>
                  <textarea
                    value={resolutionReason}
                    onChange={(event) => setResolutionReason(event.target.value)}
                    rows={4}
                    className="mt-2 w-full resize-none rounded-md border border-border bg-background px-3 py-2 text-sm text-foreground outline-none transition-colors placeholder:text-muted-foreground focus:border-primary"
                    placeholder={
                      resolutionStatus === "missed"
                        ? "What stopped you from entering this idea?"
                        : "What changed or invalidated this idea?"
                    }
                  />
                  <p className="mt-2 text-[11px] text-muted-foreground">
                    Add a short reason before saving so the review is useful later.
                  </p>
                  <div className="mt-3 grid grid-cols-2 gap-2">
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => {
                        setResolutionStatus(null);
                        setResolutionReason("");
                      }}
                      disabled={update.isPending}
                    >
                      Cancel
                    </Button>
                    <Button
                      type="button"
                      variant={resolutionStatus === "invalid" ? "destructive" : "default"}
                      onClick={() => patchStatus(resolutionStatus, resolutionReason)}
                      disabled={update.isPending || !resolutionReason.trim()}
                    >
                      Save {resolutionStatus}
                    </Button>
                  </div>
                </div>
              ) : (
                <div className="grid grid-cols-2 gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => setResolutionStatus("missed")}
                    disabled={update.isPending}
                  >
                    Missed
                  </Button>
                  <Button
                    type="button"
                    variant="destructive"
                    onClick={() => setResolutionStatus("invalid")}
                    disabled={update.isPending}
                  >
                    Invalid
                  </Button>
                </div>
              )}
            </div>
          )}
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

function statusVariant(status: TradeIdeaStatus) {
  if (status === "entered") return "success-light";
  if (status === "pending") return "warning-light";
  if (status === "invalid") return "destructive-light";
  return "outline";
}

function directionVariant(direction: string) {
  if (direction === "short") return "destructive-light";
  if (direction === "long") return "success-light";
  return "outline";
}

function normalizeIdeaStatus(status: TradeIdeaStatus | string): TradeIdeaStatus {
  const value = status.toLowerCase().trim();
  if (value === "entered" || value === "missed" || value === "invalid") return value;
  return "pending";
}

function stripHtml(value: string) {
  return value.replace(/<[^>]+>/g, " ").replace(/\s+/g, " ").trim();
}

function marketLabel(value: string) {
  switch (value) {
    case "forex":
      return "Forex";
    case "crypto":
      return "Crypto";
    case "stocks":
    case "stock":
      return "Stocks";
    case "options":
    case "option":
      return "Options";
    case "etf":
      return "ETF";
    case "commodities":
    case "future":
      return "Commodities";
    default:
      return value;
  }
}

function appendResolutionNote(body: string, status: "missed" | "invalid", reason: string) {
  const cleanReason = reason.trim();
  if (!cleanReason) return body;
  const label = status === "missed" ? "Missed reason" : "Invalid reason";
  const note = `<p><strong>${label}:</strong> ${escapeHtml(cleanReason)}</p>`;
  return body.trim() ? `${body}\n\n${note}` : note;
}

function escapeHtml(value: string) {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}
