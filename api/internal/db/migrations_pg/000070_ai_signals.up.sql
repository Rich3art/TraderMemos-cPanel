CREATE TABLE IF NOT EXISTS ai_signal_settings (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  enabled INTEGER NOT NULL DEFAULT 0,
  base_url TEXT NOT NULL DEFAULT '',
  api_key TEXT NOT NULL DEFAULT '',
  model TEXT NOT NULL DEFAULT '',
  custom_prompt TEXT NOT NULL DEFAULT '',
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ai_signals (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  account_id TEXT REFERENCES accounts(id) ON DELETE SET NULL,
  setup_id TEXT REFERENCES setups(id) ON DELETE SET NULL,
  converted_trade_id TEXT REFERENCES trades(id) ON DELETE SET NULL,
  symbol TEXT NOT NULL DEFAULT '',
  market TEXT NOT NULL DEFAULT '',
  direction TEXT NOT NULL DEFAULT '',
  timeframe TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'draft',
  entry_price DOUBLE PRECISION,
  stop_loss DOUBLE PRECISION,
  take_profit DOUBLE PRECISION,
  risk_reward DOUBLE PRECISION,
  confidence_score DOUBLE PRECISION,
  confidence_label TEXT NOT NULL DEFAULT '',
  reasoning TEXT NOT NULL DEFAULT '',
  market_context TEXT NOT NULL DEFAULT '',
  news_context TEXT NOT NULL DEFAULT '',
  economic_event_context TEXT NOT NULL DEFAULT '',
  invalidation TEXT NOT NULL DEFAULT '',
  expires_at TIMESTAMP,
  model TEXT NOT NULL DEFAULT '',
  prompt_snapshot TEXT NOT NULL DEFAULT '',
  source_context TEXT NOT NULL DEFAULT '{}',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ai_signals_user_status ON ai_signals(user_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_ai_signals_user_symbol ON ai_signals(user_id, symbol);
