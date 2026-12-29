//go:build staging

package staging

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"

	"github.com/anhhuy0501/Construction-task-management/internal/postgres"
)

const base = "http://127.0.0.1:18083"

func TestRelease(t *testing.T) {
	t.Run("demo", func(t *testing.T) { exercise(t, 1) })
	t.Run("load", func(t *testing.T) { exercise(t, 12) })
}

func exercise(t *testing.T, count int) {
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	u, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil || u.Host == "" {
		t.Fatal("set TEST_DATABASE_URL to a disposable PostgreSQL URL")
	}
	db, err := postgres.Open(u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	schema := "stage_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	db.SetMaxOpenConns(1)
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema+"; SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := db.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	command := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Getenv("STAGING_API"), args...)
		cmd.Env = append(os.Environ(), "DATABASE_URL="+u.String(), "HTTP_ADDR=127.0.0.1:18083")
		cmd.Stderr = os.Stderr
		return cmd
	}
	if err := command("migrate").Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO projects(name) VALUES ('Stage');
 INSERT INTO users(name,token_digest) VALUES ('crew',sha256('crew')),('manager',sha256('manager'));
 INSERT INTO memberships VALUES (1,1,'crew'),(1,2,'manager')`); err != nil {
		t.Fatal(err)
	}
	srv := command()
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = srv.Process.Signal(os.Interrupt)
		if err := srv.Wait(); err != nil {
			t.Error(err)
		}
	}()
	client := http.Client{Timeout: 3 * time.Second}
	for i := 0; i < 60; i++ {
		resp, err := client.Get(base + "/readyz")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
		if i == 59 {
			t.Fatal("release unavailable")
		}
	}
	request := func(actor, path, body string, out any) error {
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req, err := http.NewRequestWithContext(ctx, method, base+"/v1/"+path, bytes.NewBufferString(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+actor)
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode/100 != 2 {
			return fmt.Errorf("%s returned %d", path, resp.StatusCode)
		}
		return json.NewDecoder(resp.Body).Decode(out)
	}
	approve := func() error {
		var task postgres.Task
		const path = "projects/1/tasks"
		if err := request("manager", path, `{"assignee_id":1,"description":"Frame","location":"L3","due_date":"2027-01-15"}`, &task); err != nil {
			return err
		}
		route := fmt.Sprintf("%s/%d", path, task.ID)
		for i, action := range []string{"start", "submit", "correct", "submit", "approve"} {
			actor, reason := "crew", ""
			if action == "approve" || action == "correct" {
				actor = "manager"
			}
			if action == "correct" {
				reason = `,"reason":"Realign frame"`
			}
			if err := request(actor, route+"/actions", fmt.Sprintf(`{"action":%q,"version":%d%s}`, action, i+1, reason), &task); err != nil {
				return err
			}
		}
		if task.Status != "DONE" || task.Version != 6 {
			return fmt.Errorf("unexpected task %+v", task)
		}
		var history []postgres.Entry
		if err := request("crew", route+"/history", "", &history); err != nil {
			return err
		}
		states := []string{"OPEN", "IN_PROGRESS", "IN_REVIEW", "IN_PROGRESS", "IN_REVIEW", "DONE"}
		if len(history) != len(states) {
			return fmt.Errorf("incomplete history: %d", len(history))
		}
		for i, e := range history {
			if e.Version != int64(i+1) || e.Status != states[i] || e.Actor != []int64{2, 1, 1, 2, 1, 2}[i] || e.Occurred.IsZero() {
				return fmt.Errorf("unexpected entry %+v", e)
			}
			if i > 0 && (e.Previous == nil || *e.Previous != states[i-1]) {
				return fmt.Errorf("broken history at %d", i)
			}
			if i == 3 && (e.Reason == nil || *e.Reason != "Realign frame") {
				return fmt.Errorf("missing correction reason")
			}
			if count == 1 {
				t.Logf("task=%d version=%d actor=%d status=%s", task.ID, e.Version, e.Actor, e.Status)
			}
		}
		return nil
	}
	run := func(q string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	run("ALTER TABLE inbox RENAME TO offline")

	start := time.Now()
	results := make(chan error, count)
	for range count {
		go func() { results <- approve() }()
	}
	for range count {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("approvals=%d elapsed=%s", count, time.Since(start))
	for {
		var pending, attempts int
		if err := db.QueryRowContext(ctx, "SELECT count(*),coalesce(sum(attempts),0) FROM outbox WHERE delivered_at IS NULL").Scan(&pending, &attempts); err != nil {
			t.Fatal(err)
		}
		if pending != count {
			t.Fatalf("expected %d pending events, got %d", count, pending)
		}
		if attempts >= 2 {
			t.Logf("inbox unavailable, pending=%d attempts=%d", pending, attempts)
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	start = time.Now()
	run("ALTER TABLE offline RENAME TO inbox")
	for {
		var inbox []postgres.Notification
		if err := request("crew", "notifications", "", &inbox); err != nil {
			t.Fatal(err)
		}
		var pending int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM outbox WHERE delivered_at IS NULL").Scan(&pending); err != nil {
			t.Fatal(err)
		}
		if len(inbox) == count && pending == 0 {
			ids := map[int64]bool{}
			tasks := map[int64]bool{}
			for _, n := range inbox {
				if n.Version != 6 || ids[n.ID] || tasks[n.Task] {
					t.Fatalf("unexpected notification %+v", n)
				}
				ids[n.ID] = true
				tasks[n.Task] = true
			}
			t.Logf("recovered in %s, pending=0, unique notifications=%d", time.Since(start), len(ids))
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}
