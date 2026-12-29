package httpapi

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

type metrics struct {
	requests, errors, conflicts, nanos atomic.Uint64
}

type response struct {
	http.ResponseWriter
	code int
	task int64
}

func (w *response) WriteHeader(code int) {
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}

func observe(mux *http.ServeMux, db *sql.DB) http.Handler {
	var m metrics
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		var pending int64
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM outbox WHERE delivered_at IS NULL").Scan(&pending); err != nil {
			http.Error(w, "metrics unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		fmt.Fprintf(w, `# TYPE tasks_request_duration_seconds summary
tasks_request_duration_seconds_sum %g
tasks_request_duration_seconds_count %d
# TYPE tasks_errors_total counter
tasks_errors_total %d
# TYPE tasks_conflicts_total counter
tasks_conflicts_total %d
# TYPE tasks_notifications_pending gauge
tasks_notifications_pending %d
`, float64(m.nanos.Load())/1e9, m.requests.Load(), m.errors.Load(), m.conflicts.Load(), pending)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		var id [16]byte
		rand.Read(id[:])
		requestID := hex.EncodeToString(id[:])
		w.Header().Set("X-Request-ID", requestID)
		rw := &response{ResponseWriter: w, code: 200}
		mux.ServeHTTP(rw, r)
		elapsed := time.Since(start)
		m.requests.Add(1)
		m.nanos.Add(uint64(elapsed))
		if rw.code >= 500 {
			m.errors.Add(1)
		}
		if rw.code == 409 {
			m.conflicts.Add(1)
		}
		if rw.task == 0 {
			rw.task = positive(r.PathValue("id"))
		}
		slog.Info("request", "request_id", requestID, "route", r.Pattern, "method", r.Method, "status", rw.code, "duration_ms", elapsed.Milliseconds(), "project_id", positive(r.PathValue("project")), "task_id", rw.task)
	})
}
