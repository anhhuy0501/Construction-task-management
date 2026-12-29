import { watchProject } from "./events";
import { useState, useEffect, type FormEvent } from "react";
import { createRoot } from "react-dom/client";
import {
  HardHat,
  ArrowRight,
  KeyRound,
  LogOut,
  Plus,
  RefreshCw,
  MapPin,
  CalendarDays,
  X,
  UserRound,
} from "lucide-react";
import "./style.css";

const labels = {
  OPEN: "Open",
  IN_PROGRESS: "In progress",
  IN_REVIEW: "In review",
  DONE: "Done",
};
type Status = keyof typeof labels;
type Project = { id: number; name: string; role: "manager" | "crew" };
type Task = {
  id: number;
  description: string;
  location: string;
  due_date: string;
  assignee_id: number;
  status: Status;
  version: number;
};
type Entry = {
  actor_id: number;
  new_status: Status;
  reason: string | null;
  version: number;
};
type Session = { token: string; projects: Project[] };

async function api<T>(token: string, path: string, body?: object): Promise<T> {
  const response = await fetch("/v1/projects" + path, {
    method: body ? "POST" : "GET",
    headers: {
      Authorization: "Bearer " + token,
      "Content-Type": "application/json",
    },
    body: JSON.stringify(body),
  });
  if (!response.ok) {
    const messages: Record<number, string> = {
      401: "Invalid access token. Sign in again.",
      403: "This action requires the assigned crew member or a manager.",
      404: "Project or task unavailable.",
      409: "Task changed. Review the latest status before trying again.",
      422: "Check the assignment, date and project membership.",
    };
    throw new Error(
      messages[response.status] || "Request failed. Please try again.",
    );
  }
  return response.json();
}
const brand = (
  <strong className="brand">
    <HardHat />
    Siteboard
  </strong>
);
function App() {
  const [session, setSession] = useState<Session>();
  const [project, setProject] = useState<Project>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  async function login(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const token = String(new FormData(e.currentTarget).get("token")).trim();
    setBusy(true);
    setError("");
    try {
      const projects = await api<Project[]>(token, "");
      if (!projects.length)
        throw new Error("No project memberships for this account.");
      setProject(projects[0]);
      setSession({ projects, token });
    } catch (e) {
      setError(String(e));
    } finally {
      setBusy(false);
    }
  }
  if (!session || !project)
    return (
      <main className="login">
        <section className="poster">
          {brand}
          <div>
            <small>FIELD OPERATIONS &nbsp; / &nbsp; 01</small>
            <h1>
              From assignment
              <br />
              to inspection.
            </h1>
          </div>
        </section>
        <form onSubmit={login}>
          <small>PROJECT ACCESS</small>
          <h2>Open your workspace</h2>
          <p>Use your manager or crew token to view your projects.</p>
          <label>
            <KeyRound /> Access token
            <input
              name="token"
              type="password"
              placeholder="Enter bearer token"
              required
              autoComplete="off"
            />
          </label>
          {error && <p role="alert">{error}</p>}
          <button disabled={busy}>
            {busy ? "Connecting…" : "Open board"}
            <ArrowRight />
          </button>
          <p>Tokens stay in this tab until you reload or sign out.</p>
        </form>
      </main>
    );
  return (
    <>
      <header>
        {brand}
        <select
          aria-label="Project"
          value={project.id}
          onChange={(e) =>
            setProject(
              session.projects.find((p) => p.id === Number(e.target.value)),
            )
          }
        >
          {session.projects.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
        <span>{project.role}</span>
        <button aria-label="Sign out" onClick={() => setSession(undefined)}>
          <LogOut />
        </button>
      </header>
      <Board key={project.id} project={project} token={session.token} />
    </>
  );
}

function Board({ project, token }: { project: Project; token: string }) {
  const path = "/" + project.id + "/tasks";
  const manager = project.role === "manager";
  const [tasks, setTasks] = useState<Task[]>([]);
  const [panel, setPanel] = useState<Task | "new">();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(true);
  const [liveStatus, setLiveStatus] = useState("");
  // A REST response can arrive after a newer snapshot or a successful save.
  function apply(updates: Task[]) {
    setTasks((previous) => {
      const tasks = new Map(previous.map((task) => [task.id, task]));
      for (const task of updates) {
        if ((tasks.get(task.id)?.version ?? 0) < task.version)
          tasks.set(task.id, task);
      }
      return Array.from(tasks.values()).sort((a, b) => b.id - a.id);
    });
    setPanel((current) => {
      if (!current || current === "new") return current;
      return (
        updates.find(
          (t) => t.id === current.id && t.version > current.version,
        ) ?? current
      );
    });
  }
  async function sync() {
    apply(await api<Task[]>(token, path));
  }
  async function load() {
    setBusy(true);
    setError("");
    try {
      await sync();
    } catch (e) {
      setError(String(e));
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void load();
    return watchProject(token, project.id, sync, setLiveStatus);
  }, [project.id, token]);
  async function save(body: object) {
    if (!panel) return;
    setBusy(true);
    setError("");
    try {
      const updated = await api<Task>(
        token,
        panel === "new" ? path : path + "/" + panel.id + "/actions",
        body,
      );
      setPanel((current) => (current === "new" ? updated : current));
      apply([updated]);
    } catch (e) {
      setError(String(e));
    } finally {
      setBusy(false);
    }
  }
  function close() {
    setPanel(undefined);
    setError("");
  }
  const alert = error && <p role="alert">{error}</p>;
  return (
    <main className="workspace">
      <div className="tools">
        <div>
          <small>{project.name}</small>
          <h2>Task board</h2>
        </div>
        <button
          disabled={busy}
          className="outline"
          aria-label="Refresh"
          onClick={load}
        >
          <RefreshCw />
        </button>
        {manager && (
          <button disabled={busy} onClick={() => setPanel("new")}>
            <Plus />
            New task
          </button>
        )}
      </div>
      {liveStatus && <p role="status">{liveStatus}</p>}
      {!panel && alert}
      <div className="board">
        {Object.entries(labels).map(([status, label]) => {
          const list = tasks.filter((t) => t.status === status);
          return (
            <section key={status} className={status}>
              <h3>
                {label}
                <span>{list.length}</span>
              </h3>
              {list.length === 0 && <p>{busy ? "Loading…" : "No tasks"}</p>}
              {list.map((t) => (
                <button
                  className="card"
                  key={t.id}
                  disabled={busy}
                  onClick={() => setPanel(t)}
                >
                  <small>
                    #{t.id} · v{t.version}
                  </small>
                  <b>{t.description}</b>
                  <span>
                    <MapPin />
                    {t.location}
                  </span>
                  <span>
                    <CalendarDays />
                    {t.due_date}
                  </span>
                  <span>
                    <UserRound />
                    Crew #{t.assignee_id}
                  </span>
                </button>
              ))}
            </section>
          );
        })}
      </div>
      {panel && (
        <dialog
          ref={(el) => {
            if (el && !el.open) el.showModal();
          }}
          onCancel={(e) => {
            e.preventDefault();
            if (!busy) close();
          }}
        >
          <button
            className="outline close"
            aria-label="Close"
            disabled={busy}
            onClick={close}
          >
            <X />
          </button>
          <fieldset disabled={busy}>
            {panel === "new" ? (
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  const data = Object.fromEntries(
                    new FormData(e.currentTarget),
                  );
                  void save({ ...data, assignee_id: Number(data.assignee_id) });
                }}
              >
                <small>ASSIGNMENT</small>
                <h2>New task</h2>
                <label>
                  Description
                  <input required name="description" pattern=".*\S.*" />
                </label>
                <label>
                  Location
                  <input required name="location" pattern=".*\S.*" />
                </label>
                <label>
                  Crew ID
                  <input type="number" min="1" required name="assignee_id" />
                </label>
                <label>
                  Due date
                  <input type="date" required name="due_date" />
                </label>
                <button>Create task</button>
              </form>
            ) : (
              <Details
                key={panel.id}
                task={panel}
                token={token}
                path={path}
                manager={manager}
                save={save}
              />
            )}
          </fieldset>
          {alert}
        </dialog>
      )}
    </main>
  );
}

function Details({
  task: t,
  token,
  path,
  manager,
  save,
}: {
  task: Task;
  token: string;
  path: string;
  manager: boolean;
  save: (body: object) => void;
}) {
  const [history, setHistory] = useState<Entry[]>([]);
  const [failed, setFailed] = useState(false);
  const [reason, setReason] = useState("");
  useEffect(() => {
    let active = true;
    setFailed(false);
    api<Entry[]>(token, path + "/" + t.id + "/history")
      .then((entries) => {
        if (active) setHistory(entries);
      })
      .catch(() => {
        if (active) setFailed(true);
      });
    return () => {
      active = false;
    };
  }, [token, path, t.id, t.version]);
  useEffect(() => {
    if (t.status !== "IN_REVIEW") setReason("");
  }, [t.status]);
  function act(action: string) {
    save({
      action,
      version: t.version,
      reason: action === "correct" ? reason.trim() : undefined,
    });
  }
  return (
    <>
      <small>
        #{t.id} · {labels[t.status]} · v{t.version}
      </small>
      <h2>{t.description}</h2>
      <p>
        {t.location} · Crew #{t.assignee_id} · Due {t.due_date}
      </p>
      <h3>History</h3>
      {failed && <p role="alert">Could not load history.</p>}
      {history.map((h) => (
        <div className="event" key={h.version}>
          <b>
            v{h.version} · {labels[h.new_status]}
          </b>{" "}
          · User #{h.actor_id}
          {h.reason && <p>{h.reason}</p>}
        </div>
      ))}
      {!manager && t.status === "OPEN" && (
        <button onClick={() => act("start")}>Start work</button>
      )}
      {!manager && t.status === "IN_PROGRESS" && (
        <button onClick={() => act("submit")}>Submit for inspection</button>
      )}
      {manager && t.status === "IN_REVIEW" && (
        <>
          <label>
            Correction reason
            <input value={reason} onChange={(e) => setReason(e.target.value)} />
          </label>
          <div className="actions">
            <button
              className="outline"
              disabled={!reason.trim()}
              onClick={() => act("correct")}
            >
              Request correction
            </button>
            <button disabled={!!reason.trim()} onClick={() => act("approve")}>
              Approve
            </button>
          </div>
        </>
      )}
    </>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
