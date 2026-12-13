-- One row per user: the only sign-in currently allowed (single-device).
CREATE TABLE IF NOT EXISTS user_sessions (
    user_id    TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    session_id TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
