//go:build functional

package functional

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/anhhuy0501/Construction-task-management/internal/httpapi"
	"github.com/anhhuy0501/Construction-task-management/internal/postgres"
)

func setupAPI(t *testing.T) (*sql.DB, func(string, string, string, int) string) {
	db := database(t)
	_, err := db.Exec(`INSERT INTO projects(name) VALUES ('A'),('B');
INSERT INTO users(name,token_digest) VALUES ('worker',sha256('worker')),('boss',sha256('boss'));
INSERT INTO memberships VALUES (1,1,'crew'),(1,2,'manager'),(2,2,'manager')`)
	if err != nil {
		t.Fatal(err)
	}
	api := httpapi.New(db, new(postgres.Feed))
	call := func(token, path, body string, want int) string {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		r := httptest.NewRequest(method, "/v1/projects"+path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s got %d %s want %d", method, path, w.Code, w.Body, want)
		}
		return strings.TrimSpace(w.Body.String())
	}
	return db, call
}
func TestAssignments(t *testing.T) {
	db, call := setupAPI(t)
	const path = "/1/tasks"
	const body = `{"assignee_id":1,"description":"Frame","location":"L3","due_date":"2027-01-15"}`
	call("", "", "", 401)
	call("bad", "", "", 401)
	call("worker", "/0/tasks", "", 400)
	call("worker", path+"/invalid", "", 400)
	for _, query := range []string{"status=%zz", "status=OPEN&status=DONE", "status=UNKNOWN", "assignee_id=0", "extra=1"} {
		call("worker", path+"?"+query, "", 422)
	}
	if got := call("worker", "", "", 200); got != `[{"id":1,"name":"A","role":"crew"}]` {
		t.Fatal(got)
	}
	call("worker", "/2/tasks", "", 404)
	call("worker", path, body, 403)
	call("boss", "/2/tasks", body, 422)
	call("boss", path, body+"{}", 400)
	call("boss", path, strings.Replace(body, "L3", " ", 1), 422)
	call("boss", path+"?due_date=2027-02-29", "", 422)
	task := call("boss", path, body, 201)
	if got := call("worker", path+"/1", "", 200); got != task {
		t.Fatal(got)
	}
	call("boss", "/2/tasks/1", "", 404)
	for q, want := range map[string]string{"?status=OPEN&assignee_id=1&due_date=2027-01-15": "[" + task + "]", "?status=DONE": "[]", "?assignee_id=2": "[]", "?due_date=2027-01-16": "[]"} {
		if got := call("worker", path+q, "", 200); got != want {
			t.Fatal(q, got)
		}
	}
	var ok bool
	err := db.QueryRow(`SELECT (SELECT count(*) FROM tasks)=1 AND (SELECT count(*) FROM task_history)=1 AND EXISTS(SELECT FROM task_history WHERE actor_id=2 AND version=1 AND new_status='OPEN' AND task_id=1)`).Scan(&ok)
	if err != nil || !ok {
		t.Fatal("unexpected assignment history", err)
	}

	// Simulate unavailable tables in this test's isolated schema.
	for _, failure := range []struct{ query, path string }{
		{"ALTER TABLE tasks RENAME TO unavailable_tasks", path},
		{"ALTER TABLE projects RENAME TO unavailable_projects", ""},
		{"ALTER TABLE memberships RENAME TO unavailable_memberships", path},
		{"ALTER TABLE users RENAME TO unavailable_users", ""},
	} {
		if _, err := db.Exec(failure.query); err != nil {
			t.Fatal(err)
		}
		if got := call("worker", failure.path, "", 500); got != `{"error":"internal_error"}` {
			t.Fatalf("unexpected error response: %s", got)
		}
	}
}

func TestInspection(t *testing.T) {
	db, call := setupAPI(t)
	const path = "/1/tasks/1"
	const actions = path + "/actions"
	const history = path + "/history"
	original := call("boss", "/1/tasks", `{"assignee_id":1,"description":"Frame","location":"L3","due_date":"2027-01-15"}`, 201)
	call("boss", "/2/tasks/1/history", "", 404)
	call("worker", actions, "{", 400)
	call("worker", actions, `{"action":"unknown","version":1}`, 422)
	call("worker", actions, `{"action":"start"}`, 422)
	call("boss", actions, `{"action":"start","version":1}`, 403)
	call("worker", actions, `{"action":"submit","version":1}`, 409)
	call("worker", actions, `{"action":"start","version":2}`, 409)

	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	exec("ALTER TABLE task_history ADD CONSTRAINT simulate_failure CHECK(version=1)")
	call("worker", actions, `{"action":"start","version":1}`, 500)
	if got := call("worker", path, "", 200); got != original {
		t.Fatal("task changed after failed history write", got)
	}
	exec("ALTER TABLE task_history DROP CONSTRAINT simulate_failure")

	states := []string{"OPEN", "IN_PROGRESS", "IN_REVIEW", "IN_PROGRESS", "IN_REVIEW", "DONE"}
	for i, name := range []string{"start", "submit", "correct", "submit", "approve"} {
		actor, extra := "worker", ""
		if name == "correct" {
			call("boss", actions, `{"action":"correct","version":3,"reason":"  "}`, 422)
			extra = `,"reason":"Realign frame"`
		}
		body := fmt.Sprintf(`{"action":%q,"version":%d%s}`, name, i+1, extra)
		if name == "correct" || name == "approve" {
			call("worker", actions, body, 403)
			actor = "boss"
		}
		got := call(actor, actions, body, 200)
		var task postgres.Task
		if json.Unmarshal([]byte(got), &task) != nil || task.Version != int64(i+2) || task.Status != states[i+1] {
			t.Fatal(got)
		}
	}
	call("boss", actions, `{"action":"approve","version":6}`, 409)
	var entries []postgres.Entry
	got := call("worker", history, "", 200)
	if json.Unmarshal([]byte(got), &entries) != nil || len(entries) != len(states) {
		t.Fatal(got)
	}
	for i, e := range entries {
		if e.Actor != []int64{2, 1, 1, 2, 1, 2}[i] || e.Version != int64(i+1) || e.Status != states[i] || e.Occurred.IsZero() {
			t.Fatal(got)
		}
		if i == 0 && e.Previous != nil || i > 0 && (e.Previous == nil || *e.Previous != states[i-1]) {
			t.Fatal(got)
		}
		if i == 3 {
			if e.Reason == nil || *e.Reason != "Realign frame" {
				t.Fatal(got)
			}
		} else if e.Reason != nil {
			t.Fatal(got)
		}
	}
	exec("ALTER TABLE task_history RENAME TO unavailable_history")
	call("boss", history, "", 500)
}

func TestProjectPermissions(t *testing.T) {
	db, call := setupAPI(t)
	_, err := db.Exec(`INSERT INTO users(name,token_digest) VALUES ('other',sha256('other'));
 INSERT INTO memberships VALUES (1,3,'crew'),(2,3,'manager')`)
	if err != nil {
		t.Fatal(err)
	}
	const path = "/1/tasks/1"
	const body = `{"assignee_id":1,"description":"Frame","location":"L3","due_date":"2027-01-15"}`
	original := call("boss", "/1/tasks", body, 201)
	call("other", "/1/tasks", body, 403)
	call("other", path+"/actions", `{"action":"start","version":1}`, 403)
	call("other", path+"/actions", `{"action":"approve","version":1}`, 403)
	for _, suffix := range []string{"", "/1", "/1/history"} {
		call("worker", "/2/tasks"+suffix, "", 404)
	}
	call("worker", "/2/tasks/1/actions", `{"action":"start","version":1}`, 404)
	if call("other", path, "", 200) != original {
		t.Fatal("unauthorized mutation")
	}
	for _, headers := range [][]string{{"Basic boss"}, {"Bearer boss", "Bearer worker"}, {"Bearer boss, Bearer worker"}, {"Bearer  worker"}} {
		req := httptest.NewRequest("GET", "/v1/projects", nil)
		for _, v := range headers {
			req.Header.Add("Authorization", v)
		}
		w := httptest.NewRecorder()
		httpapi.New(db, new(postgres.Feed)).ServeHTTP(w, req)
		if w.Code != 401 {
			t.Fatalf("headers %v returned %d", headers, w.Code)
		}
	}
}

func submitted(t *testing.T) (*sql.DB, func(string, string, string, int) string) {
	t.Helper()
	db, call := setupAPI(t)
	call("boss", "/1/tasks", `{"assignee_id":1,"description":"Frame","location":"L3","due_date":"2027-01-15"}`, 201)
	call("worker", reviewPath, `{"action":"start","version":1}`, 200)
	call("worker", reviewPath, `{"action":"submit","version":2}`, 200)
	return db, call
}

const reviewPath = "/1/tasks/1/actions"
const approve = `{"action":"approve","version":3}`
const correct = `{"action":"correct","version":3,"reason":"Realign"}`

func TestStaleDecision(t *testing.T) {
	db, call := submitted(t)
	before, err := postgres.Tasks(t.Context(), db, 1, postgres.Filter{ID: 1})
	if err != nil || len(before) != 1 {
		t.Fatal(before, err)
	}
	winner := call("boss", reviewPath, correct, 200)
	if got := call("boss", reviewPath, approve, 409); got != `{"error":"stale_version"}` {
		t.Fatal(got)
	}
	// Exercise the version guard even when a competing write followed the read.
	if _, err := postgres.Advance(t.Context(), db, before[0], 2, "DONE", ""); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	if call("worker", "/1/tasks/1", "", 200) != winner {
		t.Fatal("winner overwritten")
	}
	entries, err := postgres.History(t.Context(), db, before[0])
	if err != nil || len(entries) != 4 || entries[3].Status != "IN_PROGRESS" || entries[3].Reason == nil || *entries[3].Reason != "Realign" {
		t.Fatal(entries, err)
	}
}

func TestApprovalEvent(t *testing.T) {
	db, call := submitted(t)
	call("boss", reviewPath, approve, 200)
	call("boss", reviewPath, approve, 409)
	var ok bool
	if err := db.QueryRow(`SELECT count(*)=1 AND bool_and(task_id=1 AND version=4 AND payload->>'assignee_id'='1' AND delivered_at IS NULL) FROM outbox`).Scan(&ok); err != nil || !ok {
		t.Fatal("invalid event", err)
	}
}

func TestApprovalRollback(t *testing.T) {
	db, call := submitted(t)
	if _, err := db.Exec("ALTER TABLE outbox ADD CONSTRAINT fail_event CHECK(false)"); err != nil {
		t.Fatal(err)
	}
	original := call("boss", "/1/tasks/1", "", 200)
	call("boss", reviewPath, approve, 500)
	if call("boss", "/1/tasks/1", "", 200) != original {
		t.Fatal("approval escaped rollback")
	}
	var ok bool
	if err := db.QueryRow("SELECT (SELECT count(*) FROM task_history)=3 AND NOT EXISTS(SELECT FROM outbox)").Scan(&ok); err != nil || !ok {
		t.Fatal("partial approval", err)
	}
}

func TestDelivery(t *testing.T) {
	db, call := submitted(t)
	call("boss", reviewPath, approve, 200)
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	deliver := func(want, fail bool) {
		t.Helper()
		ok, err := postgres.Deliver(t.Context(), db)
		if ok != want || (err != nil) != fail {
			t.Fatal(ok, err)
		}
	}
	exec("ALTER TABLE inbox RENAME TO offline")
	deliver(false, true)
	deliver(false, false)
	exec("ALTER TABLE offline RENAME TO inbox; UPDATE outbox SET available_at=now()")
	deliver(true, false)
	exec("UPDATE outbox SET delivered_at=NULL,available_at=now()")
	deliver(true, false)
	deliver(false, false)
	for token, want := range map[string]string{"worker": `[{"event_id":1,"task_id":1,"version":4}]`, "boss": "[]"} {
		r := httptest.NewRequest("GET", "/v1/notifications", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		httpapi.New(db, new(postgres.Feed)).ServeHTTP(w, r)
		if strings.TrimSpace(w.Body.String()) != want {
			t.Fatal(w.Body)
		}
	}
	var ok bool
	if err := db.QueryRow("SELECT attempts=3 AND delivered_at IS NOT NULL FROM outbox").Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
	exec("ALTER TABLE inbox RENAME TO offline")
	if _, err := postgres.Inbox(t.Context(), db, 1); err == nil {
		t.Fatal("expected inbox error")
	}
	exec("ALTER TABLE outbox RENAME TO offline_queue")
	deliver(false, true)
}

func TestWorker(t *testing.T) {
	db, call := submitted(t)
	call("boss", reviewPath, approve, 200)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	done := make(chan struct{})
	go func() { defer close(done); postgres.Work(ctx, db) }()
	defer func() { cancel(); <-done }()
	for {
		var delivered bool
		if err := db.QueryRowContext(ctx, "SELECT delivered_at IS NOT NULL FROM outbox").Scan(&delivered); err != nil {
			t.Fatal(err)
		}
		if delivered {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestMetrics(t *testing.T) {
	db, _ := submitted(t)
	api := httpapi.New(db, new(postgres.Feed))
	fetch := func(method, path, body string, code int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer boss")
		w := httptest.NewRecorder()
		api.ServeHTTP(w, req)
		if w.Code != code || len(w.Header().Get("X-Request-ID")) != 32 {
			t.Fatal(w.Code, w.Header())
		}
		return w.Body.String()
	}
	fetch("POST", "/v1/projects"+reviewPath, approve, 200)
	fetch("POST", "/v1/projects"+reviewPath, approve, 409)
	fetch("GET", "/readyz", "", 200)
	if _, err := db.Exec("DELETE FROM schema_migrations WHERE name='002_inbox.sql'"); err != nil {
		t.Fatal(err)
	}
	fetch("GET", "/readyz", "", 503)
	fetch("GET", "/livez", "", 200)
	got := fetch("GET", "/metrics", "", 200)
	for _, sample := range []string{"tasks_request_duration_seconds_count 5", "tasks_request_duration_seconds_sum ", "tasks_errors_total 1", "tasks_conflicts_total 1", "tasks_notifications_pending 1"} {
		if !strings.Contains(got, sample) {
			t.Fatal(got)
		}
	}
	if _, err := db.Exec("ALTER TABLE outbox RENAME TO offline"); err != nil {
		t.Fatal(err)
	}
	fetch("GET", "/metrics", "", 503)
}
