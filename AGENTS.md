# Project instructions

Read [PLAN.md](PLAN.md) before starting or resuming work. After each completed step, immediately check its box, append a dated progress entry with the result and verification, and update “Resume here” with the next action and any blockers. Leave unfinished steps unchecked and record partial progress before handing off.

## Milestone pull requests

Use a topic branch for each milestone. By default, a milestone is one numbered phase in PLAN.md or a smaller deliverable Huy identifies as important.

- Commit related changes and plan updates in focused commits. Preserve unrelated work and keep personal notes private.
- When a milestone is complete, run relevant checks, push the branch and open a GitHub pull request against the default branch. Summarize the outcome, verification and remaining risks. Link the PR in PLAN.md on the topic branch.
- Merge once checks pass and required reviews are satisfied. Prefer a merge commit when allowed. Verify the merged PR and report its URL and commit ID. If blocked, record the blocker and next action without bypassing repository protections.

Every PR must pass lint, unit, functional and end-to-end tests on its latest commit before merge. Run scripts/check locally and verify the four GitHub Actions results. A skipped, missing or failing check blocks merge. Include test evidence in the PR.
