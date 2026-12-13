-- Price alerts attached to chart drawings. Times are unix seconds.
CREATE TABLE IF NOT EXISTS drawing_alerts (
    id         TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    symbol     TEXT NOT NULL,
    status     TEXT NOT NULL,
    definition TEXT NOT NULL,
    state      TEXT NOT NULL,
    created_at BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS drawing_alerts_user ON drawing_alerts (user_id, symbol);
CREATE INDEX IF NOT EXISTS drawing_alerts_status ON drawing_alerts (status);

CREATE TABLE IF NOT EXISTS drawing_alert_events (
    id       TEXT PRIMARY KEY,
    user_id  TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    alert_id TEXT NOT NULL,
    payload  TEXT NOT NULL,
    seen     INTEGER NOT NULL DEFAULT 0,
    fired_at BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS drawing_alert_events_unseen ON drawing_alert_events (user_id, seen);
