# GitHub Actions and Jira Cloud

The Jira sync workflow targets the KAN project on anhhuy0501.atlassian.net.
Use a dedicated account with Browse Projects, Add Comments and Transition Issues
permissions in KAN. Create a [scoped Jira API token](https://id.atlassian.com/manage-profile/security/api-tokens)
with `read:jira-work` and `write:jira-work`. Store the account email as
`JIRA_EMAIL` and the token as `JIRA_API_TOKEN` under repository Settings →
Secrets and variables → Actions → Secrets. Rotate the token before expiry.
The scoped API endpoint uses the site's cloud ID in scripts/jira_sync.py.

## Linking work

Use a branch like `feat/KAN-123-filter-tasks`. Creating it moves a To Do ticket
to In Progress. Include each related key in the PR title, for example
`KAN-123 Filter tasks by assignee`. The workflow ignores keys found only in the body.
Only same-repository PRs targeting the default branch qualify.

- Opening, editing a title to add a key, or reopening posts the PR title and URL and moves active work to In Review.
- A failed Checks PR run adds a link if its head is still current.
- Closing without merging posts a comment and returns In Review to In Progress.
- A verified merge posts the merge SHA and PR link. Epic status is never changed.

For each fully delivered ticket, review its acceptance criteria and add a separate
line like the following to the PR body before merging.

```text
Completes: KAN-123
```

This line is a human scope confirmation. Review it before merge. Omit it for
partial work. Only keys also present in the title can move to Done. The workflow
reads the current PR and verifies the merge commit belongs to the default branch
before transitioning and reading back the status.

## Recovery

Check Actions → Jira sync for failures. Fix missing secrets, issue permissions
or workflow transitions. Run the workflow manually on the default branch with
the PR number to reconcile the current PR state. This can post comments and
change statuses. It does not replay past CI failures. Existing comment markers
suppress duplicate posts during sequential retries. Concurrent deliveries may
race. Check other open PRs before closing a shared ticket.
