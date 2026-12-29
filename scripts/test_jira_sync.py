import unittest
from unittest.mock import patch

import jira_sync as sync


class SyncTest(unittest.TestCase):
    def setUp(self):
        self.repo = {"full_name": "owner/project", "default_branch": "master"}
        self.payload = {"repository": self.repo, "number": 2}
        self.pr = {"head": {"repo": self.repo, "sha": "abc"}, "base": {"ref": "master"},
                   "title": "KAN-6 Fix KAN-6", "body": "Completes: KAN-6",
                   "state": "open", "merged": False, "html_url": "https://github.com/pr/2"}
        self.comments = []
        self.status = "To Do"
        self.level = 0
        self.comparison = "ahead"
        for name, handler in (("github", self.github), ("jira", self.jira)):
            mock = patch.object(sync, name, side_effect=handler)
            self.addCleanup(mock.stop)
            mock.start()

    def github(self, path):
        if path == "/pulls/2":
            return self.pr
        self.assertEqual(path, "/compare/def...master")
        return {"status": self.comparison}

    def jira(self, path, data=None):
        self.assertTrue(path.startswith("KAN-6"))
        if "/comment" in path:
            if data:
                self.comments.append(data)
            return {"comments": self.comments, "total": len(self.comments)}
        if "/transitions" in path:
            names = ["In Progress", "In Review", "Done"]
            if data:
                self.status = names[int(data["transition"]["id"])]
            return {"transitions": [{"id": str(i), "to": {"name": n}} for i, n in enumerate(names)]}
        return {"fields": {"status": {"name": self.status}, "issuetype": {"hierarchyLevel": self.level}}}

    def test_lifecycle_and_replay(self):
        sync.sync("create", dict(self.payload, ref_type="branch", ref="feat/KAN-6-fix"))
        self.assertEqual(self.status, "In Progress")
        for _ in range(2):
            sync.sync("pull_request_target", self.payload)
        self.assertEqual(self.status, "In Review")
        self.assertEqual(len(self.comments), 1)
        self.assertIn(self.pr["html_url"], str(self.comments))
        self.pr.update(state="closed", closed_at="now")
        sync.sync("pull_request_target", self.payload)
        self.assertEqual(self.status, "In Progress")
        self.pr.update(state="open")
        sync.sync("pull_request_target", dict(self.payload, action="reopened"))
        self.assertEqual(self.status, "In Review")
        self.pr.update(merged=True, state="closed", merge_commit_sha="def")
        sync.sync("pull_request_target", self.payload)
        self.assertEqual(self.status, "Done")
        self.assertEqual(len(self.comments), 4)

    def test_unverified_merge(self):
        self.pr.update(merged=True, merge_commit_sha="def")
        self.comparison = "diverged"
        with self.assertRaises(RuntimeError):
            sync.sync("pull_request_target", self.payload)
        self.assertFalse(self.comments)

    def test_partial_scope_and_epic(self):
        self.pr.update(merged=True, merge_commit_sha="def", body="Completes: KAN-7")
        sync.sync("pull_request_target", self.payload)
        self.assertEqual(self.status, "To Do")
        self.level = 1
        self.pr.update(body="Completes: KAN-6")
        sync.sync("workflow_dispatch", dict(self.payload, inputs={"number": "2"}))
        self.assertEqual(self.status, "To Do")

    def test_fork_and_missing_key(self):
        self.pr["head"]["repo"] = {"full_name": "fork/project"}
        sync.sync("pull_request_target", self.payload)
        self.pr["head"]["repo"] = self.repo
        self.pr["title"] = "OTHER-6"
        sync.sync("pull_request_target", self.payload)
        self.assertFalse(self.comments)

    def test_failed_checks(self):
        run = {"event": "pull_request", "conclusion": "failure", "id": 42,
               "head_sha": "old", "pull_requests": [{"number": 2}], "html_url": "https://github.com/run/42"}
        self.payload["workflow_run"] = run
        sync.sync("workflow_run", self.payload)
        self.assertFalse(self.comments)
        run["head_sha"] = "abc"
        sync.sync("workflow_run", self.payload)
        self.assertIn(run["html_url"], str(self.comments))
        self.assertEqual(self.status, "To Do")

    def test_readback_failure(self):
        with patch.object(sync, "jira", side_effect=[
            {"fields": {"status": {"name": "In Review"}, "issuetype": {"hierarchyLevel": 0}}},
            {"transitions": [{"to": {"name": "Done"}, "id": "41"}]},
            None, {"fields": {"status": {"name": "In Review"}}},
        ]):
            with self.assertRaisesRegex(RuntimeError, "did not reach Done"):
                sync.transition("KAN-6", "Done", {"In Review"})
