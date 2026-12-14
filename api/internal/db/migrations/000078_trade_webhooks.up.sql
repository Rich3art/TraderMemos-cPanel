-- One secret webhook per account, for trades sent in by TradingView alerts.
-- Only the SHA-256 of the secret is stored. Times are unix seconds.
CREATE TABLE IF NOT EXISTS trade_webhooks (
    id               TEXT PRIMARY KEY,
    user_id          TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id       TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    token_hash       TEXT NOT NULL UNIQUE,
    created_at       BIGINT NOT NULL,
    last_received_at BIGINT NOT NULL DEFAULT 0,
    last_ok          INTEGER NOT NULL DEFAULT 0,
    last_message     TEXT NOT NULL DEFAULT '',
    UNIQUE (user_id, account_id)
);
