CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL,
    token_digest bytea NOT NULL UNIQUE CHECK (octet_length(token_digest) = 32)
);

CREATE TABLE projects (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL CHECK (btrim(name) <> '')
);

CREATE TABLE memberships (
    project_id bigint REFERENCES projects,
    user_id bigint REFERENCES users,
    role text NOT NULL CHECK (role IN ('manager', 'crew')),
    PRIMARY KEY (project_id, user_id)
);

CREATE TABLE tasks (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id bigint NOT NULL,
    assignee_id bigint NOT NULL,
    location text NOT NULL,
    description text NOT NULL,
    due_date date NOT NULL,
    status text NOT NULL CHECK (status IN ('OPEN', 'IN_PROGRESS', 'IN_REVIEW', 'DONE')),
    version bigint NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, assignee_id) REFERENCES memberships
);
CREATE INDEX tasks_filter ON tasks (project_id, status, assignee_id, due_date);

CREATE TABLE task_history (
    project_id bigint NOT NULL,
    task_id bigint NOT NULL,
    version bigint NOT NULL,
    actor_id bigint NOT NULL,
    previous_status text,
    new_status text NOT NULL,
    reason text,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (task_id, version),
    FOREIGN KEY (project_id, task_id) REFERENCES tasks (project_id, id),
    FOREIGN KEY (project_id, actor_id) REFERENCES memberships
);

CREATE TABLE outbox (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    task_id bigint NOT NULL,
    version bigint NOT NULL,
    payload jsonb NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    available_at timestamptz NOT NULL DEFAULT now(),
    delivered_at timestamptz,
    UNIQUE (task_id, version),
    FOREIGN KEY (task_id, version) REFERENCES task_history
);
CREATE INDEX outbox_pending ON outbox (available_at, id) WHERE delivered_at IS NULL;
