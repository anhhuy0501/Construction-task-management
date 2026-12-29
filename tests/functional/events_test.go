//go:build functional

package functional

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/anhhuy0501/Construction-task-management/internal/httpapi"
	"github.com/anhhuy0501/Construction-task-management/internal/postgres"
)

func TestProjectEvents(t *testing.T) {
	db, call := setupAPI(t)
	call("", "/1/events", "", 401)
	call("worker", "/2/events", "", 404)
	call("worker", "/1/events", "", 503)
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	feed := postgres.Listen(ctx, os.Getenv("TEST_DATABASE_URL"))
	server := httptest.NewServer(httpapi.New(db, feed))
	defer server.Close()
	defer cancel()
	var stream *http.Response
	for {
		req, err := http.NewRequestWithContext(ctx, "GET", server.URL+"/v1/projects/1/events", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer worker")
		stream, err = http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if stream.StatusCode == 200 {
			break
		}
		stream.Body.Close()
		if stream.StatusCode != 503 {
			t.Fatal(stream.Status)
		}
		time.Sleep(10 * time.Millisecond)
	}
	defer stream.Body.Close()
	reader := bufio.NewReader(stream.Body)
	expect := func(data string) {
		t.Helper()
		line, err := reader.ReadString('\n')
		if err != nil || line != "data: "+data+"\n" {
			t.Fatalf("got %q, %v", line, err)
		}
		if line, err = reader.ReadString('\n'); err != nil || line != "\n" {
			t.Fatal(line, err)
		}
	}
	expect("ready")
	// A project 2 notification acts as a barrier after the rolled back insert.
	other, stop := feed.Subscribe(2)
	defer stop()
	first, remove := feed.Subscribe(1)
	defer remove()
	_, err := db.Exec(`BEGIN; INSERT INTO tasks(project_id,assignee_id,location,description,due_date,status)
 VALUES (1,1,'A','Test',CURRENT_DATE,'OPEN'); ROLLBACK; NOTIFY task_changes, '2'`)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-other:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case <-first:
		t.Fatal("unexpected invalidation")
	default:
	}
	call("boss", "/1/tasks", `{"assignee_id":1,"description":"Frame","location":"L3","due_date":"2027-01-15"}`, 201)
	expect("changed")
	if _, err = db.Exec("UPDATE users SET token_digest=sha256('new') WHERE id=1; UPDATE tasks SET version=version+1"); err != nil {
		t.Fatal(err)
	}
	if line, err := reader.ReadString('\n'); err == nil || line != "" || ctx.Err() != nil {
		t.Fatalf("revoked stream: %q %v", line, err)
	}
}
