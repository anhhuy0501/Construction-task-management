package postgres

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed *.sql
var migrations embed.FS

func Open(url string) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, fmt.Errorf("invalid database configuration")
	}
	db.SetMaxOpenConns(20)
	return db, nil
}

// Migrate applies ordered, immutable SQL files atomically under a transaction lock.
func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(398215)"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY)"); err != nil {
		return err
	}
	files, err := migrations.ReadDir(".")
	if err != nil {
		return err
	}
	for _, f := range files {
		name := f.Name()
		var applied bool
		if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM schema_migrations WHERE name=$1)", name).Scan(&applied); err != nil {
			return err
		}
		if applied {
			continue
		}
		sqlFile, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, string(sqlFile)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations VALUES ($1)", name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func Ready(db *sql.DB) func(context.Context) error {
	return func(ctx context.Context) error {
		var name string
		return db.QueryRowContext(ctx, "SELECT 'ready' WHERE (SELECT count(*) FROM schema_migrations WHERE name IN ('001_init.sql','002_inbox.sql','003_events.sql'))=3").Scan(&name)
	}
}
