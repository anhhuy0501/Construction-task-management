# Project instructions

Read [PLAN.md](PLAN.md) before starting or resuming work. After each completed step, immediately check its box, append a dated progress entry with the result and verification, and update “Resume here” with the next action and any blockers. Leave unfinished steps unchecked and record partial progress before handing off.

## Milestone pull requests

Use a topic branch for each milestone. By default, a milestone is one numbered phase in PLAN.md or a smaller deliverable Huy identifies as important.

- Commit related changes and plan updates in focused commits. Preserve unrelated work and keep personal notes private.
- When a milestone is complete, run relevant checks, push the branch and open a GitHub pull request against the default branch. Summarize the outcome, verification and remaining risks. Link the PR in PLAN.md on the topic branch.
- Merge once checks pass and required reviews are satisfied. Prefer a merge commit when allowed. Verify the merged PR and report its URL and commit ID. If blocked, record the blocker and next action without bypassing repository protections.

Every PR must pass lint, unit, functional and end-to-end tests on its latest commit before merge. Run scripts/check locally and verify lint, unit, functional, e2e, coverage and the aggregate merge-gate on GitHub Actions. Require aggregate Go statement coverage strictly above 90% before any merge, including auto-merge. A skipped, missing or failing check blocks merge. Include test evidence in the PR.

## Jira completion

Reference the relevant Jira keys in the PR. Keep linked implementation tickets open until GitHub confirms the PR merged into the default branch. A checked plan step or passing CI alone is insufficient. Verify the merge commit and ticket scope before transitioning each fully delivered ticket to Done. Read back the status and report any failed transition. Keep the parent Epic open until its full scope is delivered.

For Jira sync, put related work item keys in the PR title. After verifying scope, add one standalone `Completes: KAN-123` line per fully delivered ticket in the PR body, replacing the example key. Omit the line for partial work and Epics. Check the [Jira sync workflow](docs/jira-sync.md) result before attempting any manual transition.
