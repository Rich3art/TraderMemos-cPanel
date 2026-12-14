import { apiFetch } from "./client";

export interface TradeWebhook {
  id: string;
  account_id: string;
  created_at: number;
  /** Unix seconds; 0 until the first message arrives. */
  last_received_at: number;
  last_ok: boolean;
  last_message: string;
  /** Only returned when the webhook is created. */
  path?: string;
}

export const tradeWebhooksApi = {
  list: () => apiFetch<TradeWebhook[]>("/trade-webhooks"),
  create: (accountId: string) =>
    apiFetch<TradeWebhook>("/trade-webhooks", {
      method: "POST",
      body: JSON.stringify({ account_id: accountId }),
    }),
  remove: (id: string) =>
    apiFetch<void>(`/trade-webhooks/${encodeURIComponent(id)}`, { method: "DELETE" }),
};
