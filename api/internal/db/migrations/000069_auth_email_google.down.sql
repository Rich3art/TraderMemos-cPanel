DROP TABLE IF EXISTS email_verification_tokens;
DROP INDEX IF EXISTS idx_users_google_sub;

-- SQLite cannot drop columns without rebuilding the table. Keep the added
-- columns on downgrade so user data is not destroyed.
