package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"
)

type Notification struct {
	ID      int64 `json:"event_id"`
	Task    int64 `json:"task_id"`
	Version int64 `json:"version"`
}

func Inbox(ctx context.Context, db *sql.DB, user int64) ([]Notification, error) {
	rows, err := db.QueryContext(ctx, `SELECT i.event_id,t.id,o.version FROM inbox i
 JOIN outbox o ON o.id=i.event_id JOIN tasks t ON t.id=o.task_id
 JOIN memberships m ON m.project_id=t.project_id AND m.user_id=i.recipient_id
 WHERE i.recipient_id=$1 ORDER BY i.event_id`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Notification{}
	for rows.Next() {
		var item Notification
		if err := rows.Scan(&item.ID, &item.Task, &item.Version); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

// Deliver reserves one due event. The lease also schedules retries after crashes.
// The inbox commits independently so a lost acknowledgment is safe to replay.
func Deliver(ctx context.Context, db *sql.DB) (bool, error) {
	var id, user int64
	err := db.QueryRowContext(ctx, `UPDATE outbox SET attempts=attempts+1,
 available_at=now()+interval '2 seconds' * (1 << least(attempts,5))
 WHERE id=(SELECT id FROM outbox WHERE delivered_at IS NULL AND available_at<=now()
 ORDER BY available_at,id LIMIT 1 FOR UPDATE SKIP LOCKED)
 RETURNING id,(payload->>'assignee_id')::bigint`).Scan(&id, &user)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO inbox(event_id,recipient_id) VALUES($1,$2)
 ON CONFLICT(event_id) DO NOTHING`, id, user); err != nil {
		return false, err
	}
	_, err = db.ExecContext(ctx, "UPDATE outbox SET delivered_at=now() WHERE id=$1 AND delivered_at IS NULL", id)
	return true, err
}

func Work(ctx context.Context, db *sql.DB) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for range 100 {
				ok, err := Deliver(ctx, db)
				if err != nil {
					slog.Error("notification delivery failed", "error", err)
				}
				if !ok || err != nil {
					break
				}
			}
		}
	}
}
