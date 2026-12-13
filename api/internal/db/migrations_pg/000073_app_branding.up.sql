CREATE TABLE IF NOT EXISTS app_branding (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  app_name TEXT NOT NULL DEFAULT 'TraderMemos',
  favicon_url TEXT NOT NULL DEFAULT '',
  updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO app_branding (id, app_name, favicon_url)
VALUES (1, 'TraderMemos', '')
ON CONFLICT (id) DO NOTHING;
