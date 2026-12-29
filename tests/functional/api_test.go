//go:build functional

package functional

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anhhuy0501/Construction-task-management/internal/httpapi"
)

func TestAssignments(t *testing.T) {
	db := database(t)
	_, err := db.Exec(`INSERT INTO projects(name) VALUES ('A'),('B');
INSERT INTO users(name,token_digest) VALUES ('worker',sha256('worker')),('boss',sha256('boss'));
INSERT INTO memberships VALUES (1,1,'crew'),(1,2,'manager'),(2,2,'manager')`)
	if err != nil {
		t.Fatal(err)
	}
	api := httpapi.New(db)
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
	const path = "/1/tasks"
	const body = `{"assignee_id":1,"description":"Frame","location":"L3","due_date":"2027-01-15"}`
	call("", "", "", 401)
	call("bad", "", "", 401)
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
	err = db.QueryRow(`SELECT (SELECT count(*) FROM tasks)=1 AND (SELECT count(*) FROM task_history)=1 AND EXISTS(SELECT FROM task_history WHERE actor_id=2 AND version=1 AND new_status='OPEN' AND task_id=1)`).Scan(&ok)
	if err != nil || !ok {
		t.Fatal("unexpected assignment history", err)
	}
}
