import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Bell, Trash2 } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";
import { Modal } from "@/components/Modal";
import { fieldInputClass } from "@/components/field-styles";
import { useToastManager } from "@/components/Toast";
import { Button } from "@/components/ui/button";
import {
  drawingAlertsApi,
  type AlertCondition,
  type AlertNotify,
  type AlertTrigger,
  type DrawingAlert,
} from "@/lib/api/drawingAlerts";
import type { BarInterval } from "@/lib/api/market";
import { ALERT_SOUNDS, playAlertSound } from "@/lib/alertSound";
import { inferMarketFromSymbol } from "@/lib/marketInference";
import type { ChartDrawing } from "./TradeChart";

const CONDITIONS: [AlertCondition, string][] = [
  ["crossing", "Crossing"],
  ["crossing_up", "Crossing up"],
  ["crossing_down", "Crossing down"],
  ["greater_than", "Greater than"],
  ["less_than", "Less than"],
];
const TRIGGERS: [AlertTrigger, string][] = [
  ["once", "Once only"],
  ["once_per_bar", "Once per bar"],
  ["once_per_bar_close", "Once per bar close"],
  ["once_per_minute", "Once per minute"],
];
type Expiry = "open" | "day" | "week" | "month" | "custom";
const EXPIRIES: [Expiry, string][] = [
  ["open", "Open-ended (won't expire)"],
  ["day", "End of day"],
  ["week", "1 week"],
  ["month", "1 month"],
  ["custom", "Custom date"],
];
const INTERVAL_NAMES: Record<BarInterval, string> = {
  "1": "1m",
  "5": "5m",
  "15": "15m",
  "60": "1h",
  "240": "4h",
  D: "1D",
};
const LINE_NAMES: Record<string, string> = {
  horizontal: "Horizontal line",
  trendline: "Trend line",
  ray: "Ray",
  arrow: "Arrow",
};

export function canAlert(drawing: ChartDrawing) {
  return drawing.type in LINE_NAMES;
}

function price(n: number) {
  return n.toFixed(Math.abs(n) < 10 ? 5 : 2);
}

function describe(drawing: ChartDrawing) {
  const name = LINE_NAMES[drawing.type] ?? drawing.type.replace("-", " ");
  if (drawing.type === "horizontal") return `${name} at ${price(drawing.price)}`;
  if (drawing.type === "vertical") return "Vertical marker";
  return `${name} ${price(drawing.from.price)} to ${price(drawing.to.price)}`;
}

function expiryUnix(expiry: Expiry, custom: string): number {
  const now = new Date();
  if (expiry === "open") return 0;
  if (expiry === "day") now.setHours(23, 59, 0, 0);
  else if (expiry === "week") now.setDate(now.getDate() + 7);
  else if (expiry === "month") now.setMonth(now.getMonth() + 1);
  else return Math.floor(new Date(custom).getTime() / 1000);
  return Math.floor(now.getTime() / 1000);
}

/** The lines on a chart, each with its alerts. */
export function ChartLineAlerts({
  symbol,
  interval,
  drawings,
  openFor,
  onOpenForChange,
  onRemoveDrawing,
}: {
  symbol: string;
  interval: BarInterval;
  drawings: ChartDrawing[];
  /** Drawing whose alert dialog is open. */
  openFor: string | null;
  onOpenForChange: (id: string | null) => void;
  onRemoveDrawing: (id: string) => void;
}) {
  const queryClient = useQueryClient();
  const toast = useToastManager();
  const alertsQ = useQuery({
    queryKey: ["drawing-alerts", symbol],
    queryFn: () => drawingAlertsApi.list(symbol),
    enabled: Boolean(symbol),
    retry: false,
  });
  const alerts = Array.isArray(alertsQ.data) ? alertsQ.data : [];
  const remove = useMutation({
    mutationFn: (id: string) => drawingAlertsApi.remove(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["drawing-alerts"] }),
    onError: (error) => toast.add({ title: "Could not delete alert", description: error.message }),
  });

  if (drawings.length === 0 && alerts.length === 0) return null;
  const selected = drawings.find((d) => d.id === openFor && canAlert(d));

  return (
    <div className="flex flex-col gap-1 rounded-md bg-muted/50 p-2">
      <ul className="flex flex-col" aria-label="Lines on this chart">
        {drawings.map((drawing) => (
          <li key={drawing.id} className="flex items-center justify-between gap-2 py-0.5 text-xs">
            <span className="truncate tabular-nums">{describe(drawing)}</span>
            <span className="flex shrink-0 items-center gap-1">
              {canAlert(drawing) && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  aria-label={`Add alert on ${describe(drawing)}`}
                  onClick={() => onOpenForChange(drawing.id)}
                >
                  <Bell size={13} strokeWidth={1.5} aria-hidden />
                  Add alert
                </Button>
              )}
              <Button
                type="button"
                variant="ghost"
                size="icon"
                aria-label={`Remove ${describe(drawing)}`}
                onClick={() => onRemoveDrawing(drawing.id)}
              >
                <Trash2 size={13} strokeWidth={1.5} aria-hidden />
              </Button>
            </span>
          </li>
        ))}
      </ul>
      {alerts.length > 0 && (
        <ul className="flex flex-col" aria-label={`Alerts on ${symbol}`}>
          {alerts.map((alert) => (
            <AlertRow key={alert.id} alert={alert} onDelete={() => remove.mutate(alert.id)} />
          ))}
        </ul>
      )}
      {selected && (
        <AlertDialog
          key={selected.id}
          symbol={symbol}
          interval={interval}
          drawing={selected}
          onClose={() => onOpenForChange(null)}
        />
      )}
    </div>
  );
}

function AlertRow({ alert, onDelete }: { alert: DrawingAlert; onDelete: () => void }) {
  const d = alert.definition;
  const condition = CONDITIONS.find(([v]) => v === d.condition)?.[1] ?? d.condition;
  const label = d.name || `${condition} ${(LINE_NAMES[d.line.type] ?? d.line.type).toLowerCase()}`;
  return (
    <li className="flex items-center justify-between gap-2 py-0.5 text-xs">
      <span className="flex min-w-0 items-center gap-1.5">
        <Bell size={12} strokeWidth={1.5} className="shrink-0 text-primary" aria-hidden />
        <span className="truncate">
          {label} · {INTERVAL_NAMES[d.interval]} · {alert.status}
        </span>
      </span>
      <Button
        type="button"
        variant="ghost"
        size="icon"
        aria-label={`Delete alert ${label}`}
        onClick={onDelete}
      >
        <Trash2 size={13} strokeWidth={1.5} aria-hidden />
      </Button>
    </li>
  );
}

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="grid grid-cols-[96px_1fr] items-center gap-3 text-sm">
      <span className="text-muted-foreground">{label}</span>
      {children}
    </label>
  );
}

function Check({
  label,
  hint,
  checked,
  onChange,
}: {
  label: string;
  hint: string;
  checked: boolean;
  onChange: (v: boolean) => void;
}) {
  return (
    <label className="flex cursor-pointer items-start gap-2.5">
      <input
        type="checkbox"
        aria-label={label}
        className="mt-1 size-4 accent-[var(--color-primary)]"
        checked={checked}
        onChange={(e) => onChange(e.target.checked)}
      />
      <span className="flex flex-col">
        <span className="text-sm">{label}</span>
        <span className="text-xs text-muted-foreground">{hint}</span>
      </span>
    </label>
  );
}

const selectClass = `${fieldInputClass} w-full px-2 text-sm`;

function AlertDialog({
  symbol,
  interval,
  drawing,
  onClose,
}: {
  symbol: string;
  interval: BarInterval;
  drawing: ChartDrawing;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const toast = useToastManager();
  const [condition, setCondition] = useState<AlertCondition>("crossing");
  const [trigger, setTrigger] = useState<AlertTrigger>("once");
  const [expiry, setExpiry] = useState<Expiry>("month");
  const [custom, setCustom] = useState("");
  const [name, setName] = useState("");
  const [message, setMessage] = useState(
    `${symbol}, ${INTERVAL_NAMES[interval]} Crossing ${(LINE_NAMES[drawing.type] ?? "line").toLowerCase()}`,
  );
  const [edited, setEdited] = useState(false);
  const [notify, setNotify] = useState<AlertNotify>({
    app: true,
    toast: true,
    email: true,
    webhook: false,
    webhook_url: "",
    sound: true,
    sound_name: "thin",
    sound_repeat: false,
    plain_text: false,
    plain_email: "",
    weekdays_only: false,
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
  });
  const set = <K extends keyof AlertNotify>(key: K, value: AlertNotify[K]) =>
    setNotify((n) => ({ ...n, [key]: value }));

  // The default message names the condition until the user writes their own.
  useEffect(() => {
    if (edited) return;
    const label = CONDITIONS.find(([v]) => v === condition)?.[1] ?? "";
    setMessage(
      `${symbol}, ${INTERVAL_NAMES[interval]} ${label} ${(LINE_NAMES[drawing.type] ?? "line").toLowerCase()}`,
    );
  }, [condition, edited, symbol, interval, drawing.type]);

  const create = useMutation({
    mutationFn: () => {
      const line =
        drawing.type === "horizontal"
          ? { id: drawing.id, type: drawing.type, price: drawing.price }
          : drawing.type === "vertical"
            ? { id: drawing.id, type: drawing.type }
            : { id: drawing.id, type: drawing.type, from: drawing.from, to: drawing.to };
      return drawingAlertsApi.create(symbol, {
        instrument_type: inferMarketFromSymbol(symbol),
        interval,
        line,
        condition,
        trigger,
        expires_at: expiryUnix(expiry, custom),
        name: name.trim(),
        message,
        notify,
      });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["drawing-alerts"] });
      toast.add({ title: "Alert created", description: message });
      onClose();
    },
  });

  const customInvalid = expiry === "custom" && !(new Date(custom).getTime() > Date.now());

  return (
    <Modal
      open
      onOpenChange={(open) => !open && onClose()}
      title={`Create alert on ${symbol}, ${INTERVAL_NAMES[interval]}`}
      className="z-[80] max-h-[min(92vh,820px)] max-w-[min(480px,96vw)]"
      overlayClassName="z-[75]"
      bodyClassName="p-4 overflow-y-auto"
      footer={
        <>
          <Button type="button" variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button
            type="button"
            disabled={create.isPending || customInvalid}
            onClick={() => create.mutate()}
          >
            Create
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-3">
        <Row label="Condition">
          <select
            aria-label="Condition"
            className={selectClass}
            value={condition}
            onChange={(e) => setCondition(e.target.value as AlertCondition)}
          >
            {CONDITIONS.map(([v, l]) => (
              <option key={v} value={v}>
                {l}
              </option>
            ))}
          </select>
        </Row>
        <Row label="Line">
          <span className="truncate text-sm tabular-nums">{describe(drawing)}</span>
        </Row>
        <Row label="Trigger">
          <select
            aria-label="Trigger"
            className={selectClass}
            value={trigger}
            onChange={(e) => setTrigger(e.target.value as AlertTrigger)}
          >
            {TRIGGERS.map(([v, l]) => (
              <option key={v} value={v}>
                {l}
              </option>
            ))}
          </select>
        </Row>
        <Row label="Expiration">
          <select
            aria-label="Expiration"
            className={selectClass}
            value={expiry}
            onChange={(e) => setExpiry(e.target.value as Expiry)}
          >
            {EXPIRIES.map(([v, l]) => (
              <option key={v} value={v}>
                {l}
              </option>
            ))}
          </select>
        </Row>
        {expiry === "custom" && (
          <Row label="Expires on">
            <input
              type="datetime-local"
              aria-label="Expiry date"
              className={selectClass}
              value={custom}
              onChange={(e) => setCustom(e.target.value)}
            />
          </Row>
        )}
        <Row label="Alert name">
          <input
            aria-label="Alert name"
            className={selectClass}
            value={name}
            maxLength={200}
            onChange={(e) => setName(e.target.value)}
          />
        </Row>
        <label className="flex flex-col gap-1 text-sm">
          <span className="text-muted-foreground">Message</span>
          <textarea
            aria-label="Message"
            className="min-h-24 rounded-lg border border-input bg-background p-2 text-sm"
            value={message}
            maxLength={4000}
            onChange={(e) => {
              setEdited(true);
              setMessage(e.target.value);
            }}
          />
        </label>
        <select
          aria-label="Add placeholder"
          className={selectClass}
          value=""
          onChange={(e) => {
            setEdited(true);
            setMessage((m) => `${m} ${e.target.value}`.trim());
          }}
        >
          <option value="">Add placeholder</option>
          {["ticker", "interval", "price", "open", "high", "low", "close", "time"].map((p) => (
            <option key={p} value={`{{${p}}}`}>
              {`{{${p}}}`}
            </option>
          ))}
        </select>

        <div className="mt-2 text-sm font-semibold">Notifications</div>
        <Check
          label="Notify in app"
          hint="Push notification in the mobile app."
          checked={notify.app}
          onChange={(v) => set("app", v)}
        />
        <Check
          label="Show toast notification"
          hint="Notification in the page corner while this site is open."
          checked={notify.toast}
          onChange={(v) => set("toast", v)}
        />
        <Check
          label="Send email"
          hint="To your account email. Needs email set up in Settings."
          checked={notify.email}
          onChange={(v) => set("email", v)}
        />
        <Check
          label="Webhook URL"
          hint="Sends a POST request with your message."
          checked={notify.webhook}
          onChange={(v) => set("webhook", v)}
        />
        {notify.webhook && (
          <input
            aria-label="Webhook address"
            className={selectClass}
            placeholder="https://"
            value={notify.webhook_url}
            onChange={(e) => set("webhook_url", e.target.value)}
          />
        )}
        <Check
          label="Play sound"
          hint="While this site is open."
          checked={notify.sound}
          onChange={(v) => set("sound", v)}
        />
        {notify.sound && (
          <div className="grid grid-cols-[1fr_1fr_auto] gap-2">
            <select
              aria-label="Sound"
              className={selectClass}
              value={notify.sound_name}
              onChange={(e) => set("sound_name", e.target.value)}
            >
              {ALERT_SOUNDS.map((s) => (
                <option key={s} value={s}>
                  {s[0]!.toUpperCase() + s.slice(1)}
                </option>
              ))}
            </select>
            <select
              aria-label="Sound repeat"
              className={selectClass}
              value={notify.sound_repeat ? "repeat" : "once"}
              onChange={(e) => set("sound_repeat", e.target.value === "repeat")}
            >
              <option value="once">Once</option>
              <option value="repeat">Five times</option>
            </select>
            <Button
              type="button"
              variant="outline"
              onClick={() => playAlertSound(notify.sound_name, notify.sound_repeat)}
            >
              Test
            </Button>
          </div>
        )}
        <Check
          label="Send plain text"
          hint="Your message only, to another email address."
          checked={notify.plain_text}
          onChange={(v) => set("plain_text", v)}
        />
        {notify.plain_text && (
          <input
            type="email"
            aria-label="Plain text email address"
            className={selectClass}
            value={notify.plain_email}
            onChange={(e) => set("plain_email", e.target.value)}
          />
        )}
        <Row label="Schedule">
          <select
            aria-label="Notification schedule"
            className={selectClass}
            value={notify.weekdays_only ? "weekdays" : "always"}
            onChange={(e) => set("weekdays_only", e.target.value === "weekdays")}
          >
            <option value="always">24/7</option>
            <option value="weekdays">Weekdays only</option>
          </select>
        </Row>
        {create.isError && (
          <p role="alert" className="m-0 text-xs text-destructive">
            {create.error.message}
          </p>
        )}
      </div>
    </Modal>
  );
}
