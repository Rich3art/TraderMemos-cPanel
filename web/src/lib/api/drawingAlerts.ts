import { apiFetch, qs } from "./client";
import type { BarInterval } from "./market";

export type AlertCondition =
  | "crossing"
  | "crossing_up"
  | "crossing_down"
  | "greater_than"
  | "less_than";
export type AlertTrigger = "once" | "once_per_bar" | "once_per_bar_close" | "once_per_minute";

export interface AlertLine {
  id: string;
  type: string;
  price?: number;
  from?: { time: number; price: number };
  to?: { time: number; price: number };
}

export interface AlertNotify {
  app: boolean;
  toast: boolean;
  email: boolean;
  webhook: boolean;
  webhook_url: string;
  sound: boolean;
  sound_name: string;
  sound_repeat: boolean;
  plain_text: boolean;
  plain_email: string;
  weekdays_only: boolean;
  timezone: string;
}

export interface AlertDefinition {
  instrument_type: string;
  interval: BarInterval;
  line: AlertLine;
  condition: AlertCondition;
  trigger: AlertTrigger;
  /** Unix seconds; 0 never expires. */
  expires_at: number;
  name: string;
  message: string;
  notify: AlertNotify;
}

export interface DrawingAlert {
  id: string;
  symbol: string;
  status: "active" | "triggered" | "expired";
  definition: AlertDefinition;
  created_at: number;
}

export interface DrawingAlertEvent {
  id: string;
  title: string;
  body: string;
  toast: boolean;
  sound: boolean;
  sound_name: string;
  sound_repeat: boolean;
}

export const drawingAlertsApi = {
  list: (symbol: string) => apiFetch<DrawingAlert[]>(`/drawing-alerts${qs({ symbol })}`),
  create: (symbol: string, definition: AlertDefinition) =>
    apiFetch<DrawingAlert>("/drawing-alerts", {
      method: "POST",
      body: JSON.stringify({ symbol, definition }),
    }),
  remove: (id: string) =>
    apiFetch<void>(`/drawing-alerts/${encodeURIComponent(id)}`, { method: "DELETE" }),
  takeEvents: () =>
    apiFetch<DrawingAlertEvent[]>("/drawing-alerts/events/take", { method: "POST" }),
};
