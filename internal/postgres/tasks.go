package postgres

import (
	"context"
	"database/sql"
)

type Project struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}
type Assignment struct {
	Assignee    int64  `json:"assignee_id"`
	Location    string `json:"location"`
	Description string `json:"description"`
	Due         string `json:"due_date"`
}
type Task struct {
	Assignment
	ID      int64  `json:"id"`
	Project int64  `json:"project_id"`
	Version int64  `json:"version"`
	Status  string `json:"status"`
}
type Filter struct {
	ID, Assignee int64
	Status, Due  string
}

func Projects(ctx context.Context, db *sql.DB, user int64) ([]Project, error) {
	rows, err := db.QueryContext(ctx, `SELECT p.id,p.name,m.role FROM projects p JOIN memberships m ON p.id=m.project_id WHERE m.user_id=$1 ORDER BY p.id`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Project{}
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Role); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func Tasks(ctx context.Context, db *sql.DB, project int64, f Filter) ([]Task, error) {
	rows, err := db.QueryContext(ctx, `SELECT id,assignee_id,location,description,to_char(due_date,'YYYY-MM-DD'),status,version
FROM tasks WHERE project_id=$1 AND ($2::bigint=0 OR id=$2)
AND ($3::bigint=0 OR assignee_id=$3) AND ($4::text='' OR status=$4)
AND ($5::text='' OR due_date=NULLIF($5,'')::date) ORDER BY id`, project, f.ID, f.Assignee, f.Status, f.Due)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		t := Task{Project: project}
		if err := rows.Scan(&t.ID, &t.Assignee, &t.Location, &t.Description, &t.Due, &t.Status, &t.Version); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Assign writes the task and its first history entry in one statement.
func Assign(ctx context.Context, db *sql.DB, project, user int64, a Assignment) (Task, error) {
	t := Task{Project: project, Assignment: a}
	err := db.QueryRowContext(ctx, `WITH created AS (
 INSERT INTO tasks(project_id,assignee_id,location,description,due_date,status)
 SELECT project_id,user_id,$3,$4,$5,'OPEN' FROM memberships
 WHERE project_id=$1 AND user_id=$2 AND role='crew'
 RETURNING project_id,id,status,version
)
INSERT INTO task_history(project_id,task_id,actor_id,new_status,version)
SELECT project_id,id,$6,status,version FROM created RETURNING task_id,new_status,version`, project, a.Assignee, a.Location, a.Description, a.Due, user).Scan(&t.ID, &t.Status, &t.Version)
	return t, err
}
