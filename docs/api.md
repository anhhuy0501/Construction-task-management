# HTTP contract

## Implemented probes

GET /livez returns 200 with `{"status":"alive"}`. GET /readyz checks all three database migrations within two seconds. It returns 200 with `{"status":"ready"}` or 503 with `{"status":"unavailable"}`. Both are public JSON endpoints. POST returns 405.

## Business endpoints

Send an Authorization bearer token whose SHA-256 digest is stored in users.token_digest. Managers assign tasks to crew members of the same project. Use JSON request bodies and ISO calendar dates. A user must belong to the project. Project and task IDs are positive integers. The routes below are relative to /v1.

| Method and path | Permission and input | Success |
| --- | --- | --- |
| GET /notifications | Authenticated recipient with current project membership | 200 approval notifications ordered by event_id, each with task_id and version |
| GET /projects | Authenticated user | 200 list of memberships with project ID, name and role |
| GET /projects/{project}/events | Member, bearer header | 200 text/event-stream or 503 while the listener reconnects |
| GET /projects/{project}/tasks | Member, optional status, assignee_id and due_date filters | 200 array of tasks |
| POST /projects/{project}/tasks | Manager, assignment body below | 201 task in OPEN at version 1 |
| GET /projects/{project}/tasks/{id} | Member | 200 task |
| GET /projects/{project}/tasks/{id}/history | Member | 200 entries ordered by version |
| POST /projects/{project}/tasks/{id}/actions | Assignee for start or submit, manager for correct or approve | 200 updated task |

Assignment example

```json
{"assignee_id":7,"location":"Level 3","description":"Install door frames","due_date":"2027-01-15"}
```

Task responses add id, project_id, version and status. History entries include actor_id, previous_status, new_status, reason, version and occurred_at.

Action example

```json
{"action":"correct","version":3,"reason":"Realign frame"}
```

Every action requires the last observed version. Use `start`, `submit`, `correct` or `approve`. Corrections require a nonblank reason. Omit the reason for other actions. Each successful action increments the version and appends a history entry in the same SQL statement. See the [transition table](../README.md#workflow).

Errors use a stable code, for example `{"error":"stale_version"}`. Return 400 for malformed input, 401 for absent or invalid credentials, 403 for insufficient permissions, 404 for inaccessible projects or absent tasks, 409 for stale versions or invalid transitions and 422 for invalid fields.

## Operations

Responses include X-Request-ID. Request logs contain route patterns, status,
duration, project and task IDs. Restrict GET /metrics to the monitoring network.
Prometheus reports request duration sum and count, 5xx errors, 409 conflicts
and pending notifications. A failed backlog query returns 503.

## Live task updates

Open `GET /v1/projects/{project}/events` with the same Authorization header as the board.
Expect `data: ready` after subscription, then `data: changed` for committed task
inserts or updates in this project. Frames end with two LF characters.
Fetch the current tasks on both messages, including after reconnect.
Changes can coalesce and there is no event replay. Refresh open history when
the task version increases. The server rechecks access before each change
and each 10-second heartbeat comment. Reauthenticate after a 401 or lost access.

Run migrations before starting the API. Each instance reserves one dedicated
PostgreSQL session for `LISTEN task_changes`. Use a direct connection or
session pooling and disable HTTP proxy buffering. A lost listener closes
its streams so clients reconnect and recover missed changes from REST.
