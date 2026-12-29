//go:build functional

package functional

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/anhhuy0501/Construction-task-management/internal/httpapi"
	"github.com/anhhuy0501/Construction-task-management/internal/postgres"
)

func TestConcurrentReview(t *testing.T) {
	db, call := submitted(t)
	call("worker", "/2/tasks/1/history", "", 404)
	call("boss", "/2/tasks/1/actions", approve, 404)
	var schema string
	if err := db.QueryRow("SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatal(err)
	}
	// Use independent sessions so the fixture connection limit cannot serialize reviewers.
	u, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	second, err := postgres.Open(u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err := second.Ping(); err != nil {
		t.Fatal(err)
	}
	type result struct {
		code int
		body string
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	for body, api := range map[string]http.Handler{approve: httpapi.New(db, new(postgres.Feed)), correct: httpapi.New(second, new(postgres.Feed))} {
		go func() {
			r := httptest.NewRequest("POST", "/v1/projects"+reviewPath, strings.NewReader(body))
			r.Header.Set("Authorization", "Bearer boss")
			w := httptest.NewRecorder()
			<-start
			api.ServeHTTP(w, r)
			results <- result{w.Code, strings.TrimSpace(w.Body.String())}
		}()
	}
	close(start)
	win, lose := <-results, <-results
	if win.code == 409 {
		win, lose = lose, win
	}
	if win.code != 200 || lose.code != 409 || lose.body != `{"error":"stale_version"}` || call("boss", "/1/tasks/1", "", 200) != win.body {
		t.Fatal(win, lose)
	}
	events, err := postgres.History(t.Context(), db, postgres.Task{Project: 1, ID: 1})
	if err != nil || len(events) != 4 || events[2].Status != "IN_REVIEW" || events[3].Version != 4 || !strings.Contains(win.body, `"status":"`+events[3].Status+`"`) {
		t.Fatal(events, err)
	}
	last := events[3]
	var count int
	if err := db.QueryRow("SELECT count(*) FROM outbox").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if last.Status == "DONE" {
		if count != 1 || last.Reason != nil {
			t.Fatal(last, count)
		}
	} else if last.Status != "IN_PROGRESS" || last.Reason == nil || *last.Reason != "Realign" || count != 0 {
		t.Fatal(last, count)
	}
}

func TestLostAcknowledgment(t *testing.T) {
	db, call := submitted(t)
	call("boss", reviewPath, approve, 200)
	// Fail only the acknowledgement after the recipient commits.
	if _, err := db.Exec("ALTER TABLE outbox ADD CONSTRAINT lost_ack CHECK(delivered_at IS NULL)"); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.Deliver(t.Context(), db); err == nil {
		t.Fatal("expected lost acknowledgement")
	}
	if _, err := db.Exec("ALTER TABLE outbox DROP CONSTRAINT lost_ack; UPDATE outbox SET available_at=now()"); err != nil {
		t.Fatal(err)
	}
	if ok, err := postgres.Deliver(t.Context(), db); !ok || err != nil {
		t.Fatal(ok, err)
	}
	list, err := postgres.Inbox(t.Context(), db, 1)
	if err != nil || len(list) != 1 || list[0].ID != 1 {
		t.Fatal(list, err)
	}
}
