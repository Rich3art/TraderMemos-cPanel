package drawalerts

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
)

// Store is hand-written SQL that runs on both SQLite and Postgres.
type Store struct {
	DB       *sql.DB
	Postgres bool
}

// bind rewrites ? placeholders to $n for Postgres.
func (s Store) bind(q string) string {
	if !s.Postgres {
		return q
	}
	var b strings.Builder
	n := 0
	for _, r := range q {
		if r == '?' {
			n++
			b.WriteString("$" + strconv.Itoa(n))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (s Store) Insert(ctx context.Context, a Alert) error {
	def, err := json.Marshal(a.Definition)
	if err != nil {
		return err
	}
	state, err := json.Marshal(a.State)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, s.bind(`INSERT INTO drawing_alerts
(id, user_id, symbol, status, definition, state, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`),
		a.ID, a.UserID, a.Symbol, a.Status, string(def), string(state), a.CreatedAt)
	return err
}

func (s Store) query(ctx context.Context, where string, args ...any) ([]Alert, error) {
	rows, err := s.DB.QueryContext(ctx, s.bind(`SELECT id, user_id, symbol, status, definition, state, created_at
FROM drawing_alerts `+where+` ORDER BY created_at DESC`), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Alert{}
	for rows.Next() {
		var a Alert
		var def, state string
		if err := rows.Scan(&a.ID, &a.UserID, &a.Symbol, &a.Status, &def, &state, &a.CreatedAt); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(def), &a.Definition) != nil || json.Unmarshal([]byte(state), &a.State) != nil {
			continue
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s Store) ForUser(ctx context.Context, userID, symbol string) ([]Alert, error) {
	if symbol == "" {
		return s.query(ctx, `WHERE user_id = ?`, userID)
	}
	return s.query(ctx, `WHERE user_id = ? AND symbol = ?`, userID, symbol)
}

func (s Store) Active(ctx context.Context) ([]Alert, error) {
	return s.query(ctx, `WHERE status = ?`, StatusActive)
}

// Save records progress. It leaves a deleted alert deleted.
func (s Store) Save(ctx context.Context, a Alert) error {
	state, err := json.Marshal(a.State)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, s.bind(`UPDATE drawing_alerts SET status = ?, state = ? WHERE id = ?`),
		a.Status, string(state), a.ID)
	return err
}

func (s Store) Delete(ctx context.Context, userID, id string) (bool, error) {
	res, err := s.DB.ExecContext(ctx, s.bind(`DELETE FROM drawing_alerts WHERE id = ? AND user_id = ?`), id, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// Event is a fired alert waiting to be shown in the web app.
type Event struct {
	ID          string `json:"id"`
	AlertID     string `json:"alert_id"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	Toast       bool   `json:"toast"`
	Sound       bool   `json:"sound"`
	SoundName   string `json:"sound_name"`
	SoundRepeat bool   `json:"sound_repeat"`
	FiredAt     int64  `json:"fired_at"`
}

func (s Store) AddEvent(ctx context.Context, userID string, e Event) error {
	payload, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, s.bind(`INSERT INTO drawing_alert_events (id, user_id, alert_id, payload, fired_at)
VALUES (?, ?, ?, ?, ?)`), e.ID, userID, e.AlertID, string(payload), e.FiredAt)
	return err
}

// TakeEvents returns events not yet shown and marks them shown.
func (s Store) TakeEvents(ctx context.Context, userID string) ([]Event, error) {
	rows, err := s.DB.QueryContext(ctx, s.bind(`SELECT payload FROM drawing_alert_events
WHERE user_id = ? AND seen = 0 ORDER BY fired_at LIMIT 20`), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var payload string
		var e Event
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(payload), &e) == nil {
			out = append(out, e)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Release the connection before writing: SQLite may only have one.
	rows.Close()
	for _, e := range out {
		if _, err := s.DB.ExecContext(ctx, s.bind(`UPDATE drawing_alert_events SET seen = 1 WHERE id = ?`), e.ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}
