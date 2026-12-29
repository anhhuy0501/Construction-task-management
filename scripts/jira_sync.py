"""Synchronize trusted repository events with Jira Cloud."""
import base64
import json
import os
import re
import urllib.parse
import urllib.request

CLOUD = "5aade425-b3f6-42eb-8c9e-45f776ed5afc"
KEY = re.compile(r"(?<![A-Za-z0-9])KAN-[1-9][0-9]*(?![A-Za-z0-9])")


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


def request(url, auth, data=None):
    body = None if data is None else json.dumps(data).encode()
    req = urllib.request.Request(url, body, {
        "Authorization": auth, "Content-Type": "application/json",
        "Accept": "application/json",
    })
    with urllib.request.build_opener(NoRedirect).open(req, timeout=20) as response:
        return json.loads(response.read() or b"null")


def github(path):
    return request("https://api.github.com/repos/" + os.environ["GITHUB_REPOSITORY"] + path,
                   "Bearer " + os.environ["GH_TOKEN"])


def jira(path, data=None):
    email, token = os.environ["JIRA_EMAIL"], os.environ["JIRA_API_TOKEN"]
    if not email or not token:
        raise RuntimeError("Configure JIRA_EMAIL and JIRA_API_TOKEN in Actions secrets")
    auth = base64.b64encode(f"{email}:{token}".encode()).decode()
    return request(f"https://api.atlassian.com/ex/jira/{CLOUD}/rest/api/3/issue/{path}",
                   "Basic " + auth, data)


def comment(key, message, url, marker):
    path = key + "/comment"
    start = 0
    while True:
        page = jira(f"{path}?startAt={start}&maxResults=100")
        for entry in page["comments"]:
            if marker in json.dumps(entry["body"]):
                return
        start += len(page["comments"])
        if start >= page["total"]:
            break
        if not page["comments"]:
            raise RuntimeError("Incomplete Jira comment page")
    content = [{"type": "text", "text": message}, {"type": "hardBreak"},
               {"type": "text", "text": url, "marks": [{"type": "link", "attrs": {"href": url}}]},
               {"type": "hardBreak"}, {"type": "text", "text": marker}]
    jira(path, {"body": {"type": "doc", "version": 1,
                         "content": [{"type": "paragraph", "content": content}]}})


def transition(key, target, allowed):
    path = key + "?fields=status,issuetype"
    fields = jira(path)["fields"]
    current = fields["status"]["name"]
    if fields["issuetype"]["hierarchyLevel"] >= 1 or current == target:
        return
    if current not in allowed:
        if target == "Done":
            raise RuntimeError(f"{key} cannot close from {current}")
        return
    route = key + "/transitions"
    choices = jira(route)["transitions"]
    match = next((t for t in choices if t["to"]["name"] == target), None)
    if not match:
        raise RuntimeError(f"{key} has no transition to {target}")
    jira(route, {"transition": {"id": match["id"]}})
    if jira(path)["fields"]["status"]["name"] != target:
        raise RuntimeError(f"{key} did not reach {target}")
    print(f"{key} moved to {target}")


def sync(event, payload):
    repo = payload["repository"]
    default = repo["default_branch"]
    if event == "create":
        if payload["ref_type"] == "branch":
            for key in sorted(set(KEY.findall(payload["ref"]))):
                transition(key, "In Progress", {"To Do"})
        return

    run = payload.get("workflow_run")
    if run:
        if run["conclusion"] != "failure" or run["event"] != "pull_request":
            return
        numbers = [p["number"] for p in run["pull_requests"]]
        if not numbers:
            numbers = [p["number"] for p in github(f"/commits/{run['head_sha']}/pulls")]
    elif event == "workflow_dispatch":
        numbers = [int(payload["inputs"]["number"])]
    else:
        numbers = [payload["number"]]

    for number in numbers:
        pr = github(f"/pulls/{number}")
        if (pr["head"]["repo"] or {}).get("full_name") != repo["full_name"] or pr["base"]["ref"] != default:
            continue
        keys = set(KEY.findall(pr["title"]))
        if not keys:
            print(f"PR #{number} has no KAN key in its title")
            continue
        if run and (pr["state"] != "open" or run["head_sha"] != pr["head"]["sha"]):
            continue
        url = pr["html_url"]
        marker = f"[github:{repo['full_name']}#{number}:"
        complete = set()
        if run:
            action = "Checks failed"
            url = run["html_url"]
            marker += f"failure-{run['id']}"
        elif pr["merged"]:
            sha = pr["merge_commit_sha"]
            comparison = github(f"/compare/{sha}...{urllib.parse.quote(default, safe='')}")
            if comparison["status"] not in ("ahead", "identical"):
                raise RuntimeError("Merge commit missing from default branch")
            action = f"Merged into {default} at {sha}"
            marker += "merged"
            complete = set(re.findall(r"^Completes: (KAN-[1-9][0-9]*)[ \t\r]*$", pr["body"] or "", re.M))
        elif pr["state"] == "closed":
            action = "Closed without merge"
            marker += "closed-" + pr["closed_at"]
        else:
            action = "Reopened" if payload.get("action") == "reopened" else "Opened"
            marker += action.lower()
        for key in sorted(keys):
            comment(key, f"{action} · PR #{number} — {pr['title']}", url, marker + "]")
            if run:
                continue
            if pr["merged"]:
                if key in complete:
                    transition(key, "Done", {"To Do", "In Progress", "In Review"})
            elif pr["state"] == "closed":
                transition(key, "In Progress", {"In Review"})
            else:
                transition(key, "In Review", {"To Do", "In Progress"})


if __name__ == "__main__":
    with open(os.environ["GITHUB_EVENT_PATH"]) as source:
        sync(os.environ["GITHUB_EVENT_NAME"], json.load(source))
