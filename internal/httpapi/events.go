package httpapi

import (
	"io"
	"net/http"
	"time"
)

const eventsRoute = "GET /v1/projects/{project}/events"

func (w *response) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (a api) events(w http.ResponseWriter, r *http.Request, project, user int64, digest [32]byte) {
	changes, unsubscribe := a.feed.Subscribe(project)
	if changes == nil {
		respond(w, 503, "events_unavailable", nil)
		return
	}
	defer unsubscribe()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	controller := http.NewResponseController(w)
	heartbeat := time.NewTicker(10 * time.Second)
	defer heartbeat.Stop()
	frame := "data: ready\n\n"
	for {
		if controller.SetWriteDeadline(time.Now().Add(15*time.Second)) != nil {
			return
		}
		if _, err := io.WriteString(w, frame); err != nil || controller.Flush() != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case _, ok := <-changes:
			if !ok {
				return
			}
			frame = "data: changed\n\n"
		case <-heartbeat.C:
			frame = ": heartbeat\n\n"
		}
		var allowed bool
		if err := a.db.QueryRowContext(r.Context(), `SELECT EXISTS (
   SELECT FROM memberships m JOIN users u ON u.id=m.user_id
   WHERE m.project_id=$1 AND u.id=$2 AND u.token_digest=$3)`, project, user, digest[:]).Scan(&allowed); err != nil || !allowed {
			return
		}
	}
}
