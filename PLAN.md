# Construction Task Management plan

## Resume here

Finish Cloud acceptance for 10.3 and 10.4 after [PR #16](https://github.com/anhhuy0501/Construction-task-management/pull/16). Verify PDC restrictions, disconnect and recovery, then compare live panels and request filters. Check Jira sync for merged PR #17 before 12.1.

## 1. Design and setup

- [x] 1.1 Document service boundaries and the PostgreSQL schema, including membership, task history and outbox events.
- [x] 1.2 Initialize the Go service, migrations and Docker Compose. Verify a clean local startup.
- [x] 1.3 Specify API requests, responses, permissions and errors.

## 2. Assignment and inspection

- [x] 2.1 Implement project and task endpoints with assignment and filtering.
- [x] 2.2 Enforce the README transitions and record each change and correction reason atomically.
- [x] 2.3 Authenticate callers and enforce project membership, roles and assignee permissions.

## 3. Reliable updates and notifications

- [x] 3.1 Reject stale versions with HTTP 409 and preserve the winning review.
- [x] 3.2 Save the approval and its notification event in one transaction.
- [x] 3.3 Implement delivery retries and deduplicate notifications by event ID.

## 4. Automated verification

- [x] 4.1 Cover allowed and rejected transitions with table-driven Go tests.
- [x] 4.2 Test correction history, cross-project access denial and simultaneous reviews. Verify one winning decision and one history entry for it.
- [x] 4.3 Test rollback and duplicate delivery, then generate a coverage report.

## 5. Delivery

- [x] 5.1 Run builds and tests in GitHub Actions.
- [x] 5.2 Add linting, security scans and merge checks.
- [x] 5.3 Build a release and verify deployment to staging.
- [x] 5.4 Implement Jira sync and test lifecycle events with simulated Jira responses.
- [x] 5.5 Verify live Jira comments on a linked PR and its confirmed merge.
- [x] 5.6 Require passing tests and Go statement coverage above 90% on every PR (KAN-7).

## 6. Operations

- [x] 6.1 Track latency, errors, conflicts and pending notifications in Prometheus and Grafana.
- [x] 6.2 Add structured request and task logs, health checks and database readiness.
- [x] 6.3 Exercise concurrent load and notification outages. Record observed recovery.

## 7. Documentation and demo

- [x] 7.1 Document setup, migrations, design decisions and recovery procedures.
- [x] 7.2 Script approval during an outage, inspect retries, restore delivery and verify a single notification.
- [x] 7.3 Rehearse the demo and explain concurrency, failure handling and deployment trade-offs.

## 8. Demo UI

- [x] 8.1 (KAN-25) Build a simple browser UI using the existing bearer-token API. Demonstrate a manager assigning a task, a crew member starting and submitting it, and the manager requesting a correction and approving the resubmission. Show the current role, task status, version and history.

## 9. Real-time task updates

- [x] 9.1 Stream committed task changes via PostgreSQL LISTEN/NOTIFY and authenticated SSE. Resync the board and open details across sessions (KAN-26).

## 10. Centralized logging

- [x] 10.1 [KAN-27](https://anhhuy0501.atlassian.net/browse/KAN-27) Provision local ClickHouse storage for project logs.
- [x] 10.2 [KAN-28](https://anhhuy0501.atlassian.net/browse/KAN-28) Collect and sanitize Docker Compose logs with Vector.
- [ ] 10.3 [KAN-29](https://anhhuy0501.atlassian.net/browse/KAN-29) Connect Grafana Cloud Free to local ClickHouse through PDC.
- [ ] 10.4 [KAN-30](https://anhhuy0501.atlassian.net/browse/KAN-30) Build and verify a Grafana Cloud dashboard for centralized logs.

## 11. Task transition domain

- [x] 11.1 [KAN-31](https://anhhuy0501.atlassian.net/browse/KAN-31) Document the [feature-first decision](docs/architecture.md#decision-001--organize-the-monolith-by-feature), extract task decisions and test error precedence.

## 12. Task application

- [ ] 12.1 Extract AdvanceTask with membership and conditional write interfaces. Test denied access and losing reviews with fakes.

## 13. Task adapters

- [ ] 13.1 Migrate assignment, reads and history. Isolate SQL and HTTP behind task adapters while preserving API and SSE behavior.

## 14. Project and identity

- [ ] 14.1 Extract membership and authentication providers. Test project isolation and token revocation.

## 15. Notification

- [ ] 15.1 Isolate delivery and inbox adapters. Verify atomic approval, rollback, retries and deduplication.

## 16. Platform

- [ ] 16.1 Wire services in cmd/api and consolidate shared configuration, database setup and telemetry. Verify probes, metrics and logs.

## 17. Dependency checks

- [ ] 17.1 Enforce inward dependencies in CI and verify all suites with aggregate Go coverage above 90%.


## Progress log

- 2026-12-29 — Created the plan from the design draft and seven-stage roadmap. Confirmed that implementation has yet to start.
- 2026-12-29 — Added the progress update rule to project instructions and WSL personal context. Verified both references to PLAN.md and all 21 step IDs.
- 2026-12-29 — Defined the pull request workflow in AGENTS.md. Each numbered phase is a milestone by default. GitHub CLI and the GitHub connector are unavailable in this session. Set up GitHub access before publishing the first milestone.
- 2026-12-29 — Saved the milestone PR and merge workflow in the WSL personal context and verified it under Construction Task Management.
- 2026-12-29 — 1.1 documented boundaries and checked the schema against the workflow and cross-project membership requirements.
- 2026-12-29 — 1.2 built the Go API, added Compose and applied the migration twice on PostgreSQL 16.4. Local lint, unit, functional and E2E passed. Docker is unavailable locally.
- 2026-12-29 — 1.3 checked the HTTP contract against the workflow, separating working probes from planned routes.
- 2026-12-29 — Added the 5.1 workflow early to enforce lint, unit, functional and E2E checks on PRs. The four suites passed locally. GitHub execution remains pending.
- 2026-12-29 — Validated the workflow with actionlint. Branch feat/service-foundation targets master. Open the PR when GitHub API access is available and verify all four checks on its latest commit before merging.
- 2026-12-29 — Verified Docker Engine 26.1.3 and Compose 2.27.1 in WSL. The Compose build succeeded, PostgreSQL became healthy, migrations exited successfully and GET /readyz returned 200. All four local suites passed with containerized PostgreSQL.

- 2026-12-29 — Reopened KAN-4 and verified In Progress because Phase 1 is still unmerged. Local scripts/check passed lint, unit, functional and E2E against disposable PostgreSQL. GitHub authentication is pending for PR creation and CI verification.

- 2026-12-29 — Verified GitHub access and opened PR #1 against master. All four local suites passed on 66991b1.
- 2026-12-29 — PR #1 failed before tests because checkout v4 could not fetch SHA-256 refs. Updated checkout to v7.0.1. Local actionlint and scripts/check passed. Verify the new GitHub runs before merging.
- 2026-12-29 — Checkout succeeded. Git tracked scripts/check as 100644 despite local execute permission. Recorded mode 100755 and verified all four suites from a clean Git export. Awaiting CI.
- 2026-12-29 — Verified lint, unit, functional and E2E on f957436 for both push and PR. Confirmed PR #1 merged into master at 036d1b6e2b2d7a971820b078b92895e7175884d48b9914ee7d2b0b5c9cfb66d9 before transitioning KAN-4 to Done and verifying its parent KAN-5.
- 2026-12-29 — 5.4 added Jira REST sync and recovery instructions. Actionlint, six mocked sync tests and all four local suites passed. Live verification awaits Actions secrets.
- 2026-12-29 — 5.4 opened PR #2 and confirmed the GitHub compare API recognizes the Phase 1 merge commit on master. 5.5 remains blocked by missing Jira secrets.
- 2026-12-29 — PR #2 merged at eaf4e298364028449bbaaa801baebcbaee0b47c5c86a44648fe72eaea6ee2194 after all eight push and PR jobs passed. Manual run 52448887188 read PR #2 and skipped it because its title lacked a KAN key. Check automatic events after installation.
- 2026-12-29 — [PR #3](https://github.com/anhhuy0501/Construction-task-management/pull/3) confirmed branch creation works after installation. Two pull_request_target runs failed at startup. Use same-repository pull_request events, including edits for keys added after opening, and keep checkout on the default branch.
- 2026-12-29 — 5.5 verified PR #3 merged at 467e7d7f547bc392981302fd600fa9dd922606ff85c92274200dbf31ee344a06 after local checks and all four GitHub suites passed. GitHub runs 52449206538 and 52449312095 posted comments 10000 and 10001 on KAN-5 after the title edit and merge. Read back both comments and confirmed the Epic stayed To Do. Implementation ticket transitions have only been tested with simulated Jira responses.
- 2026-12-29 — KAN-6 completed 2.1 with authenticated project listing, manager assignment, atomic initial history, task detail and filters. All four local scripts/check suites passed using native PostgreSQL. Compose verification awaits CI.
- 2026-12-29 — Opened [PR #4](https://github.com/anhhuy0501/Construction-task-management/pull/4) for KAN-6. Verify all required suites on the final commit before merging.
- 2026-12-29 — Verified PR #4 merged into master at 0d97e46b226787e6d1af4f8af3f26958408e780debc3f22bbed39eb2d7f4be2e after all eight push and PR checks passed on 4330b6a. Jira sync run 52450497132 succeeded. Read back KAN-6 as Done and KAN-5 as To Do.
- 2026-12-29 — KAN-7 added combined Go coverage and failure-path tests. Local coverage reached 193/211 statements (91.47%). GitHub verification pending.
- 2026-12-29 — 5.6 implemented in [PR #5](https://github.com/anhhuy0501/Construction-task-management/pull/5). Local scripts/check and actionlint passed. Verified active master ruleset 30766308 requires all five jobs and merge-gate. PR run 52451233404 published the coverage artifact and GitHub blocked merging while checks were pending.
- 2026-12-29 — Verified PR #5 merged into master at bb4146ffe048e1acd028c157c9b1ec8013c2fc043f6f8f2948a8a305021c056e. All six jobs passed on both push and PR for e6d602c, including 193/211 statements (91.4692%). Jira sync 52451554036 succeeded. Confirmed KAN-7 Done and KAN-5 To Do.
- 2026-12-29 — KAN-8 completed 2.2 with inspection actions and ordered history. Local scripts/check passed including correction, resubmission, rollback and 239/261 statements (91.5709%).
- 2026-12-29 — Opened [PR #6](https://github.com/anhhuy0501/Construction-task-management/pull/6) for KAN-8. Await all six GitHub checks on the final commit.
- 2026-12-29 — Verified PR #6 merged into master at cb4d15e67bddaf32e64296308d472ac1fe9fd67ab6eb6ec054de94223f313de8 with an identical tree to b7c9ce1. All six checks passed for both push and PR. Jira sync 52465173391 succeeded. Confirmed KAN-8 Done and KAN-5 To Do.
- 2026-12-29 — KAN-9 completed 2.3. Rejected ambiguous credentials and verified project, role and assignee boundaries. scripts/check passed at 239/261 statements.
- 2026-12-29 — Opened [PR #7](https://github.com/anhhuy0501/Construction-task-management/pull/7) for KAN-9. Await final checks.
- 2026-12-29 — Verified Merge pull request #7 from anhhuy0501/feat/project-permissions at 1aea7dccebaaafc542e6d530ec0c4e5e3033f67f1bca911ec8d3698f07f14400 on master. Both GitHub suites passed. Jira sync 52465889292 succeeded. Confirmed KAN-9 Done and KAN-5 open.
- 2026-12-29 — KAN-10 completed 3.1. Functional tests verified existing HTTP 409 and conditional updates preserve the winning correction and history.
- 2026-12-29 — KAN-11 completed 3.2. Functional tests proved a single approval event and full rollback on forced outbox failure.
- 2026-12-29 — KAN-12 completed 3.3. Verified inbox outage, delayed retry and idempotent replay with scripts/check at 270/299 statements.
- 2026-12-29 — Opened [PR #8](https://github.com/anhhuy0501/Construction-task-management/pull/8) for KAN-10, KAN-11, KAN-12. Await final checks.
- 2026-12-29 — Verified Merge pull request #8 from anhhuy0501/feat/reliable-notifications at f5fc725967be46f150adb4d60fd400833e5a3c8c9b9e1e654a8169e34e14f97a on master. Both GitHub suites passed. Jira sync 52466375401 succeeded. Confirmed KAN-10, KAN-11, KAN-12 Done and KAN-5 open.
- 2026-12-29 — KAN-13 completed 4.1. Go workflow tests passed for 16 action and state combinations and malformed actions.
- 2026-12-29 — KAN-14 completed 4.2. Ten PostgreSQL runs passed for concurrent decisions, one winning history entry, cross-project denial and correction history.
- 2026-12-29 — KAN-15 completed 4.3. scripts/check passed with rollback and lost acknowledgment replay. Generated HTML coverage at 277/300 statements (92.3333%).
- 2026-12-29 — Opened [PR #9](https://github.com/anhhuy0501/Construction-task-management/pull/9) for KAN-13, KAN-14, KAN-15. Await final checks.
- 2026-12-29 — Verified Merge pull request #9 from anhhuy0501/feat/workflow-verification at 4157a8b265a86786e7692ef33bb153cdbcff4523cf37a9b0cf7388d46e518e2c on master. Both GitHub suites passed. Jira sync 52466774909 succeeded. Confirmed KAN-13, KAN-14, KAN-15 Done and KAN-5 open.
- 2026-12-29 — KAN-16 completed 5.1. GitHub run 52466963747 passed build, lint, unit, functional, E2E and coverage and uploaded the Linux archive.
- 2026-12-29 — KAN-18 completed 5.3. GitHub run 52466963747 deployed the checksummed archive in disposable staging and verified migrations, readiness, approval and inbox delivery.
- 2026-12-29 — KAN-17 completed 5.2. Actionlint, go mod verify and govulncheck passed locally. GitHub run 52466963747 passed the expanded gate including the security job.
- 2026-12-29 — Opened [PR #10](https://github.com/anhhuy0501/Construction-task-management/pull/10) for KAN-16, KAN-17, KAN-18. Await final checks.
- 2026-12-29 — Verified Merge pull request #10 from anhhuy0501/feat/release-staging at b2fa9532b1ff792de93a37ec67a932a061e83664eeb4a0e0f97dbc272184e301 on master. Both GitHub suites passed. Jira sync 52467540156 succeeded. Confirmed KAN-16, KAN-17, KAN-18 Done and KAN-5 open.
- 2026-12-29 — KAN-19 completed 6.1. Functional metric samples, dashboard JSON and Compose config verified. GitHub E2E checks live scraping and dashboard loading.
- 2026-12-29 — KAN-20 completed 6.2. TestMetrics passed request ID, healthy probes, missing migration 503 and independent liveness. Staging emitted JSON request and task logs.
- 2026-12-29 — KAN-21 completed 6.3. Local release processed 12 concurrent approvals in 57.6 ms with inbox offline. Observed 12 pending and two attempts. Recovery took 2.96 s with zero pending and 12 unique notifications.
- 2026-12-29 — Opened [PR #11](https://github.com/anhhuy0501/Construction-task-management/pull/11) for KAN-19, KAN-20, KAN-21. Await final checks.
- 2026-12-29 — Verified Merge pull request #11 from anhhuy0501/feat/operations at 1c38f2545cbb73dcd23d5e6f763ccf2c6c28c2e8f039c5f29f0287055605d9b3 on master. Both GitHub suites passed. Jira sync 52468039892 succeeded. Confirmed KAN-19, KAN-20, KAN-21 Done and KAN-5 open.
- 2026-12-29 — KAN-22 completed 7.1. Documented local provisioning, migration and rollback decisions, monitoring and delivery recovery. Verified relative links and Compose config.
- 2026-12-29 — KAN-23 completed 7.2. bash scripts/demo passed with six history versions, two failed attempts, one recovered notification and no pending events.
- 2026-12-29 — KAN-24 completed 7.3. Rehearsed full correction history and outage on one and twelve workflows. Observed 4.98 s and 2.95 s recovery with one notification per task. Recorded trade-offs in docs/operations.md.
- 2026-12-29 — Opened [PR #12](https://github.com/anhhuy0501/Construction-task-management/pull/12) for KAN-22, KAN-23, KAN-24. Await final checks.
- 2026-12-29 — Verified PR #12 merged into master at 287d3b7518269f67c3c90c83753ce70991f0bc67fce1a60f8a619d253a3e7832. All nine jobs passed on push and PR. [Staging evidence](https://github.com/anhhuy0501/Construction-task-management/actions/runs/52468323519) confirmed six versions, two attempts and one notification after 3.97 s. The 12-workflow run drained in 3.05 s with 12 unique notifications. Local coverage reached 310/333 statements and Go race tests passed. Jira sync 52468586374 succeeded. Verified KAN-22 through KAN-24 and all other children Done before closing and reading back [KAN-5](https://anhhuy0501.atlassian.net/browse/KAN-5).
- 2026-12-29 — [PR #13](https://github.com/anhhuy0501/Construction-task-management/pull/13) records final milestone verification. All planned work was delivered by PR #12.
- 2026-12-29 — Added the demo UI to the roadmap. Checked the workflow against docs/api.md and confirmed that 8.1 is the only open step.
- 2026-12-29 — Implemented 8.1 with React, TypeScript, Vite and embedded assets. A desktop manager and mobile-sized crew session completed six versions in headless Chromium against Go and disposable PostgreSQL 19. Verified invalid login, correction history and approval. scripts/check passed with 312/337 Go statements covered (92.58%). Docker access was unavailable locally.
- 2026-12-29 — Opened [PR #14](https://github.com/anhhuy0501/Construction-task-management/pull/14) against master. Await the latest CI checks and required reviews before merging.
- 2026-12-29 — PR #14 run 52472457575 passed coverage and staging but Playwright could not install Chromium on Ubuntu 26.04. Pinned only the e2e runner to Ubuntu 24.04. Recheck both CI runs before merge.
- 2026-12-29 — Added KAN-26 after verifying PR #14 is present on master at 7ba8508.
- 2026-12-29 — Implemented 9.1 (KAN-26). scripts/check passed with 378/415 statements covered (91.08%). The browser test recovered a missed creation and synchronized both open dialogs through version six without Refresh. Functional tests verified rollback, project isolation and revoked credentials.
- 2026-12-29 — Opened [PR #15](https://github.com/anhhuy0501/Construction-task-management/pull/15) against master. Go race tests passed. Await final CI checks and required reviews.
- 2027-01-02 — Completed 11.1 (KAN-31). Moved transition decisions out of HTTP and documented the migration. scripts/check passed against isolated PostgreSQL, including 383/422 Go statements (90.7583%).
- 2027-01-02 — Opened [PR #17](https://github.com/anhhuy0501/Construction-task-management/pull/17) against master. Await final checks and required reviews before merge.

- 2026-12-29 — Confirmed PR #15 merged at 94b31d3 and KAN-26 is Done. Drafted the phase 10 design and verified KAN-27 through KAN-30 are To Do under KAN-5. Implementation remains pending. Local scripts/check stopped at missing gofmt.
- 2026-12-29 — Opened draft PR #16 for design review. Relative Markdown links, staged diff checks and nine Python tests passed. Full local verification remains blocked by the missing Go toolchain.
- 2026-12-29 — Restored Go 1.27.5 and Staticcheck v0.8.2 locally. scripts/check passed lint, unit, functional, e2e and coverage with isolated PostgreSQL 16.4. Go statement coverage was 378/415 (91.0843%).
- 2026-12-29 — Implemented the phase 10 Compose overlay, SQL grants, Vector transform, PDC configuration and dashboard on PR #16. Native ClickHouse verified repeat initialization, denied cross-role operations, TTL and persistence. Vector replayed a real API request and synthetic events through stdin. The SQL lookup matched X-Request-ID, canaries were absent, and retry restored one pending row after restart. Three Vector tests and scripts/check passed (380/415, 91.5663%). Docker ingestion and Cloud acceptance remain pending.
- 2026-12-29 — Completed 10.1 and 10.2. After fixing the executable bit, the [Docker smoke test](https://github.com/anhhuy0501/Construction-task-management/actions/runs/52490631093/job/162387601567) on af8403f passed Vector tests, startup, schema initialization and API request lookup through the reader account. Both local environment files are ignored. Cloud acceptance remains pending.
- 2026-12-29 — Partial 10.3. Used sg docker for local Docker access. PDC authenticated and established remote forwarding. The first smoke test timed out, then three consecutive runs passed. A reader query found all four GET /readyz requests with status 200. Cloud data source and dashboard verification remain pending.
- 2026-12-29 — Completed 10.3. Grafana MCP reported OK for cg8q5ns24v6rka with PDC enabled and grafana_reader targeting clickhouse:9000/observability.
- 2026-12-29 — Partial 10.4. Deployed [Construction · service logs](https://indigomullet753.grafana.net/d/ctm-logs) version 1 via Grafana MCP. Read back all four panels and confirmed their SQL matches dashboard.json. Live results and request filtering remain unverified.
- 2027-01-02 — Rebased PR #16 on master (7b5e7b2) and preserved phases 11–17. scripts/check passed with disposable PostgreSQL 16 and 383/422 statements (90.7583%). Three Vector tests passed. The first smoke lookup timed out after four days of uptime. Restarting Vector recovered that request and two new smoke checks passed. All three IDs occurred once. The cause of the delay is unknown.
- 2027-01-02 — Reopened 10.3 after checking KAN-29 acceptance criteria. Grafana health passed again, but remote SQL restrictions and disconnect recovery remain unverified. For 10.4 the December traffic test recorded 90/90 successful requests locally. Cloud panel comparisons are pending.
- 2027-01-02 — [CI e2e](https://github.com/anhhuy0501/Construction-task-management/actions/runs/53320362813) missed the first request after startup. The smoke helper now waits for the pinned Vector version to report API log attachment in its current run. bash -n, two smoke checks starting immediately after a Vector restart and scripts/check passed (383/422, 90.7583%).
