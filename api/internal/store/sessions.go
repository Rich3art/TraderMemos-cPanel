package store

import (
	"context"
	"database/sql"
	"errors"
)

// SessionStore keeps the one sign-in that is currently allowed per user.
// Hand-written (not sqlc) and kept out of Querier so partial fakes keep working.
type SessionStore interface {
	// UserSessionID returns "" when the user has not signed in since
	// single-device sign-in was introduced.
	UserSessionID(ctx context.Context, userID string) (string, error)
	SetUserSessionID(ctx context.Context, userID, sessionID string) error
}

var (
	_ SessionStore = (*Queries)(nil)
	_ SessionStore = (*PG)(nil)
)

func scanSessionID(row *sql.Row) (string, error) {
	var id string
	err := row.Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

func (q *Queries) UserSessionID(ctx context.Context, userID string) (string, error) {
	return scanSessionID(q.db.QueryRowContext(ctx,
		`SELECT session_id FROM user_sessions WHERE user_id = ?`, userID))
}

func (q *Queries) SetUserSessionID(ctx context.Context, userID, sessionID string) error {
	_, err := q.db.ExecContext(ctx, `INSERT INTO user_sessions (user_id, session_id) VALUES (?, ?)
ON CONFLICT (user_id) DO UPDATE SET session_id = excluded.session_id, created_at = CURRENT_TIMESTAMP`,
		userID, sessionID)
	return err
}

func (p *PG) UserSessionID(ctx context.Context, userID string) (string, error) {
	return scanSessionID(p.db.QueryRowContext(ctx,
		`SELECT session_id FROM user_sessions WHERE user_id = $1`, userID))
}

func (p *PG) SetUserSessionID(ctx context.Context, userID, sessionID string) error {
	_, err := p.db.ExecContext(ctx, `INSERT INTO user_sessions (user_id, session_id) VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET session_id = excluded.session_id, created_at = CURRENT_TIMESTAMP`,
		userID, sessionID)
	return err
}
