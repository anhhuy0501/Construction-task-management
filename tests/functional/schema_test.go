//go:build functional

package functional

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/anhhuy0501/Construction-task-management/internal/postgres"
	"github.com/jackc/pgx/v5/pgconn"
)

func database(t *testing.T) *sql.DB {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("TEST_DATABASE_URL required")
	}
	db, err := postgres.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	db.SetMaxOpenConns(1)
	schema := "test_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema+"; SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if postgres.Ready(db)(ctx) == nil {
		t.Fatal("empty schema reported ready")
	}
	for range 2 {
		if err = postgres.Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	if err = postgres.Ready(db)(ctx); err != nil {
		t.Fatal(err)
	}
	return db
}
func TestSchema(t *testing.T) {
	db := database(t)
	ctx := t.Context()
	var err error
	_, err = db.ExecContext(ctx, `INSERT INTO projects(name) VALUES ('A'),('B');
INSERT INTO users(name,token_digest) VALUES ('worker',decode(repeat('ab',32),'hex'));
INSERT INTO memberships VALUES (1,1,'crew')`)
	if err != nil {
		t.Fatal(err)
	}
	const assign = "INSERT INTO tasks(project_id,assignee_id,location,description,due_date,status) VALUES ($1,1,'L3','Frame',current_date,'OPEN')"
	if _, err = db.ExecContext(ctx, assign, 1); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, assign, 2)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		t.Fatalf("expected foreign key violation, got %v", err)
	}
}
