CREATE TABLE IF NOT EXISTS trade_ideas (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  account_id TEXT REFERENCES accounts(id) ON DELETE SET NULL,
  setup_id TEXT REFERENCES setups(id) ON DELETE SET NULL,
  source_note_id TEXT REFERENCES journal_notes(id) ON DELETE SET NULL,
  converted_trade_id TEXT REFERENCES trades(id) ON DELETE SET NULL,
  title TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  body TEXT NOT NULL DEFAULT '',
  symbol TEXT NOT NULL DEFAULT '',
  market TEXT NOT NULL DEFAULT '',
  direction TEXT NOT NULL DEFAULT '',
  timeframe TEXT NOT NULL DEFAULT '',
  session TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'pending',
  planned_for TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE(user_id, source_note_id, symbol)
);

CREATE INDEX IF NOT EXISTS idx_trade_ideas_user_status ON trade_ideas(user_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_trade_ideas_user_symbol ON trade_ideas(user_id, symbol);
