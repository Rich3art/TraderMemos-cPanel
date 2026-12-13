import { apiFetch } from "./client";

export type AISignalStatus = "draft" | "active" | "expired" | "invalidated" | "converted" | "missed";
export type AISignalDirection = "" | "long" | "short";

export const AI_SIGNAL_MARKETS = [
  { value: "forex", label: "Forex" },
  { value: "crypto", label: "Crypto" },
  { value: "stocks", label: "Stocks" },
  { value: "options", label: "Options" },
  { value: "etf", label: "ETF" },
  { value: "commodities", label: "Commodities" },
] as const;

export interface AISignal {
  id: string;
  account_id?: string;
  setup_id?: string;
  converted_trade_id?: string;
  symbol: string;
  market: string;
  direction: AISignalDirection;
  timeframe: string;
  status: AISignalStatus;
  entry_price?: number;
  stop_loss?: number;
  take_profit?: number;
  risk_reward?: number;
  confidence_score?: number;
  confidence_label: string;
  reasoning: string;
  market_context: string;
  news_context: string;
  economic_event_context: string;
  invalidation: string;
  expires_at?: string;
  model?: string;
  created_at: string;
  updated_at: string;
}

export interface AISignalPerformanceTrade {
  signal_id: string;
  trade_id: string;
  symbol: string;
  pnl: number;
  r?: number;
}

export interface AISignalPerformanceGroup {
  key: string;
  signals: number;
  converted: number;
  trades: number;
  win_rate?: number;
  total_pnl: number;
  average_pnl?: number;
  total_r: number;
  average_r?: number;
}

export interface AISignalConfidenceBucket {
  label: string;
  signals: number;
  trades: number;
  win_rate?: number;
  average_pnl?: number;
  average_r?: number;
}

export interface AISignalPerformance {
  total_signals: number;
  converted_signals: number;
  linked_closed_trades: number;
  active_signals: number;
  draft_signals: number;
  missed_signals: number;
  invalidated_signals: number;
  expired_signals: number;
  conversion_rate?: number;
  win_rate?: number;
  total_pnl: number;
  average_pnl?: number;
  total_r: number;
  average_r?: number;
  best_trade?: AISignalPerformanceTrade;
  worst_trade?: AISignalPerformanceTrade;
  by_market: AISignalPerformanceGroup[];
  by_direction: AISignalPerformanceGroup[];
  by_timeframe: AISignalPerformanceGroup[];
  confidence_calibration: AISignalConfidenceBucket[];
}

export interface AISignalBody {
  account_id?: string;
  setup_id?: string;
  converted_trade_id?: string;
  symbol?: string;
  market?: string;
  direction?: AISignalDirection;
  timeframe?: string;
  status?: AISignalStatus;
  entry_price?: number;
  stop_loss?: number;
  take_profit?: number;
  risk_reward?: number;
  confidence_score?: number;
  confidence_label?: string;
  reasoning?: string;
  market_context?: string;
  news_context?: string;
  economic_event_context?: string;
  invalidation?: string;
  expires_at?: string;
}

export interface AISignalGenerateBody {
  account_id?: string;
  setup_id?: string;
  symbol: string;
  market: string;
  direction?: AISignalDirection;
  timeframe?: string;
  context?: string;
  news_context?: string;
  economic_event_context?: string;
}

export const aiSignalsApi = {
  list: () => apiFetch<AISignal[]>("/ai-signals"),
  performance: () => apiFetch<AISignalPerformance>("/ai-signals/performance"),
  create: (body: AISignalBody) =>
    apiFetch<AISignal>("/ai-signals", { method: "POST", body: JSON.stringify(body) }),
  generate: (body: AISignalGenerateBody) =>
    apiFetch<AISignal>("/ai-signals/generate", { method: "POST", body: JSON.stringify(body) }),
  update: (id: string, body: AISignalBody) =>
    apiFetch<AISignal>(`/ai-signals/${encodeURIComponent(id)}`, {
      method: "PATCH",
      body: JSON.stringify(body),
    }),
  delete: (id: string) =>
    apiFetch<void>(`/ai-signals/${encodeURIComponent(id)}`, { method: "DELETE" }),
};
