import { apiFetch } from "./client";

export type TradeIdeaStatus = "pending" | "entered" | "missed" | "invalid";
export type TradeIdeaDirection = "long" | "short" | "unknown";

export interface TradeIdea {
  id: string;
  account_id?: string;
  setup_id?: string;
  source_note_id?: string;
  converted_trade_id?: string;
  title: string;
  description: string;
  body: string;
  symbol: string;
  market: string;
  direction: TradeIdeaDirection;
  timeframe: string;
  session: string;
  status: TradeIdeaStatus;
  planned_for: string;
  created_at: string;
  updated_at: string;
}

export interface TradeIdeaBody {
  account_id?: string;
  setup_id?: string;
  source_note_id?: string;
  converted_trade_id?: string;
  title?: string;
  description?: string;
  body?: string;
  symbol?: string;
  market?: string;
  direction?: TradeIdeaDirection;
  timeframe?: string;
  session?: string;
  status?: TradeIdeaStatus;
  planned_for?: string;
}

export const tradeIdeasApi = {
  list: (status?: TradeIdeaStatus | "all") => {
    const q = status && status !== "all" ? `?status=${encodeURIComponent(status)}` : "";
    return apiFetch<TradeIdea[]>(`/trade-ideas${q}`);
  },
  create: (body: TradeIdeaBody) =>
    apiFetch<TradeIdea>("/trade-ideas", { method: "POST", body: JSON.stringify(body) }),
  update: (id: string, body: TradeIdeaBody) =>
    apiFetch<TradeIdea>(`/trade-ideas/${encodeURIComponent(id)}`, {
      method: "PATCH",
      body: JSON.stringify(body),
    }),
  delete: (id: string) =>
    apiFetch<void>(`/trade-ideas/${encodeURIComponent(id)}`, { method: "DELETE" }),
};
