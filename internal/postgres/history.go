package postgres

import (
	"context"
	"database/sql"
	"time"
)

type Entry struct {
	Actor    int64     `json:"actor_id"`
	Previous *string   `json:"previous_status"`
	Status   string    `json:"new_status"`
	Reason   *string   `json:"reason"`
	Version  int64     `json:"version"`
	Occurred time.Time `json:"occurred_at"`
}

func History(ctx context.Context, db *sql.DB, task Task) ([]Entry, error) {
	rows, err := db.QueryContext(ctx, `SELECT actor_id,previous_status,new_status,reason,version,occurred_at
FROM task_history WHERE project_id=$1 AND task_id=$2 ORDER BY version`, task.Project, task.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.Actor, &e.Previous, &e.Status, &e.Reason, &e.Version, &e.Occurred); err != nil {
			return nil, err
		}
		e.Occurred = e.Occurred.UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

// Advance appends history only for the version won by this update.
// A failed history insert rolls back the entire statement.
func Advance(ctx context.Context, db *sql.DB, task Task, actor int64, next, reason string) (Task, error) {
	err := db.QueryRowContext(ctx, `WITH changed AS (
 UPDATE tasks SET status=$5,version=version+1
 WHERE project_id=$1 AND id=$2 AND version=$3 AND status=$4
 RETURNING project_id,id,status,version
), recorded AS (
INSERT INTO task_history(project_id,task_id,version,actor_id,previous_status,new_status,reason)
SELECT project_id,id,version,$6,$4,status,NULLIF($7,'') FROM changed
RETURNING task_id,version,new_status
), queued AS (
 INSERT INTO outbox(task_id,version,payload)
 SELECT task_id,version,jsonb_build_object('kind','approved','assignee_id',$8::bigint)
 FROM recorded WHERE new_status='DONE'
) SELECT version,new_status FROM recorded`, task.Project, task.ID, task.Version, task.Status, next, actor, reason, task.Assignee).Scan(&task.Version, &task.Status)
	return task, err
}
