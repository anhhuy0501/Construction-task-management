package httpapi

import (
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/anhhuy0501/Construction-task-management/internal/postgres"
	"github.com/anhhuy0501/Construction-task-management/internal/task/domain"
)

//go:embed static
var frontend embed.FS

func New(db *sql.DB, feed *postgres.Feed) http.Handler {
	mux := probes(postgres.Ready(db))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, frontend, "static/dist/index.html")
	})
	mux.HandleFunc("GET /assets/{file}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, frontend, "static/dist/assets/"+r.PathValue("file"))
	})
	handler := api{db, feed}
	mux.HandleFunc(eventsRoute, handler.serve)
	mux.HandleFunc("GET /v1/notifications", handler.serve)
	mux.HandleFunc("GET /v1/projects", handler.serve)
	const path = "/v1/projects/{project}/tasks"
	mux.HandleFunc("GET "+path, handler.serve)
	mux.HandleFunc("GET "+path+"/{id}", handler.serve)
	mux.HandleFunc("POST "+path, handler.serve)
	mux.HandleFunc("POST "+path+"/{id}/actions", handler.serve)
	mux.HandleFunc("GET "+path+"/{id}/history", handler.serve)
	return observe(mux, db)
}

type api struct {
	db   *sql.DB
	feed *postgres.Feed
}

func respond(w http.ResponseWriter, code int, data any, err error) {
	if err != nil {
		code = 500
		data = "internal_error"
	}
	if code >= 400 {
		data = map[string]any{"error": data}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}
func positive(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 || s[0] == '+' {
		return 0
	}
	return n
}
func date(s string) bool {
	d, err := time.Parse(time.DateOnly, s)
	return err == nil && d.Year() > 0
}
func filter(raw string) (postgres.Filter, bool) {
	var f postgres.Filter
	q, err := url.ParseQuery(raw)
	if err != nil {
		return f, false
	}
	for k, v := range q {
		if len(v) != 1 {
			return f, false
		}
		switch k {
		case "status":
			switch v[0] {
			case "OPEN", "IN_PROGRESS", "IN_REVIEW", "DONE":
				f.Status = v[0]
			default:
				return f, false
			}
		case "assignee_id":
			f.Assignee = positive(v[0])
			if f.Assignee == 0 {
				return f, false
			}
		case "due_date":
			f.Due = v[0]
			if !date(f.Due) {
				return f, false
			}
		default:
			return f, false
		}
	}
	return f, true
}

func (a api) serve(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if len(r.Header.Values("Authorization")) != 1 || strings.ContainsAny(token, ",\r\n") || !strings.EqualFold(scheme, "Bearer") || token == "" || strings.ContainsAny(token, " \t") {
		respond(w, 401, "unauthorized", nil)
		return
	}
	digest := sha256.Sum256([]byte(token))
	var user int64
	err := a.db.QueryRowContext(ctx, "SELECT id FROM users WHERE token_digest=$1", digest[:]).Scan(&user)
	if errors.Is(err, sql.ErrNoRows) {
		respond(w, 401, "unauthorized", nil)
		return
	}
	if err != nil {
		respond(w, 500, nil, err)
		return
	}
	if r.Pattern == "GET /v1/notifications" {
		list, err := postgres.Inbox(ctx, a.db, user)
		respond(w, 200, list, err)
		return
	}
	if r.PathValue("project") == "" {
		list, err := postgres.Projects(ctx, a.db, user)
		respond(w, 200, list, err)
		return
	}
	project := positive(r.PathValue("project"))
	if project == 0 {
		respond(w, 400, "invalid_project", nil)
		return
	}
	var role string
	err = a.db.QueryRowContext(ctx, "SELECT role FROM memberships WHERE project_id=$1 AND user_id=$2", project, user).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		respond(w, 404, "not_found", nil)
		return
	}
	if err != nil {
		respond(w, 500, nil, err)
		return
	}
	if r.Pattern == eventsRoute {
		a.events(w, r, project, user, digest)
		return
	}
	if r.Method == http.MethodPost && r.PathValue("id") == "" {
		if role != "manager" {
			respond(w, 403, "forbidden", nil)
			return
		}
		a.assign(w, r, project, user)
		return
	}
	f, ok := filter(r.URL.RawQuery)
	if !ok {
		respond(w, 422, "invalid_filter", nil)
		return
	}
	if id := r.PathValue("id"); id != "" {
		f = postgres.Filter{ID: positive(id)}
		if f.ID == 0 {
			respond(w, 400, "invalid_task", nil)
			return
		}
	}
	list, err := postgres.Tasks(ctx, a.db, project, f)
	if f.ID == 0 || err != nil {
		respond(w, 200, list, err)
		return
	}
	if len(list) == 0 {
		respond(w, 404, "not_found", nil)
		return
	}
	switch {
	case r.Method == http.MethodPost:
		a.act(w, r, list[0], user, role)
	case strings.HasSuffix(r.Pattern, "/history"):
		entries, err := postgres.History(ctx, a.db, list[0])
		respond(w, 200, entries, err)
	default:
		respond(w, 200, list[0], nil)
	}
}

func (a api) assign(w http.ResponseWriter, r *http.Request, project, user int64) {
	var input postgres.Assignment
	if !decode(w, r, &input) {
		return
	}
	if input.Assignee <= 0 || strings.TrimSpace(input.Location) == "" || strings.TrimSpace(input.Description) == "" || !date(input.Due) {
		respond(w, 422, "invalid_assignment", nil)
		return
	}
	task, err := postgres.Assign(r.Context(), a.db, project, user, input)
	if errors.Is(err, sql.ErrNoRows) {
		respond(w, 422, "invalid_assignee", nil)
		return
	}
	if rw, ok := w.(*response); ok {
		rw.task = task.ID
	}
	respond(w, 201, task, err)
}

func decode(w http.ResponseWriter, r *http.Request, input any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if dec.Decode(input) != nil || dec.Decode(new(any)) != io.EOF {
		respond(w, 400, "invalid_json", nil)
		return false
	}
	return true
}

func (a api) act(w http.ResponseWriter, r *http.Request, task postgres.Task, user int64, role string) {
	var action struct {
		Name    string `json:"action"`
		Version int64  `json:"version"`
		Reason  string `json:"reason"`
	}
	if !decode(w, r, &action) {
		return
	}
	current := domain.Task{Status: task.Status, Version: task.Version, Assignee: task.Assignee}
	next, err := current.Next(domain.Action(action), user, role == "manager")
	switch err {
	case domain.ErrInvalidAction:
		respond(w, 422, "invalid_action", nil)
		return
	case domain.ErrForbidden:
		respond(w, 403, "forbidden", nil)
		return
	case domain.ErrStaleVersion:
		respond(w, 409, "stale_version", nil)
		return
	case domain.ErrInvalidTransition:
		respond(w, 409, "invalid_transition", nil)
		return
	case nil:
	default:
		respond(w, 500, nil, err)
		return
	}
	updated, err := postgres.Advance(r.Context(), a.db, task, user, next, action.Reason)
	if errors.Is(err, sql.ErrNoRows) {
		respond(w, 409, "stale_version", nil)
		return
	}
	respond(w, 200, updated, err)
}
