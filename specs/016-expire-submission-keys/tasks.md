# Tasks: Expire submission keys

## Phase1 — Setup and design
- [x] T001 Specify/clarify/plan feature016 and preserve existing retry semantics in `spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/maintenance.md`, `quickstart.md` (FR-001–008;106/155).

## Phase2 — US1 storage safety (issue155)
Goal: remove expired metadata safely; independently test mixed rows and live retries.
- [x] T002 [US1] Add real integration and invalid-input tests in `backend/tests/integration/submission_cleanup_test.go`, `backend/tests/unit/submission_cleanup_test.go` (FR-001–004,007,008; SC-001,002).
- [x] T003 [US1] Implement `backend/internal/store/postgres/submissions.go`, reusing existing time index and composite key; no new migration (FR-001–005,008).

## Phase3 — US2 bounded storage work (issue155)
- [x] T004 [US2] Trace actual cleanup SQL and measure rollback-protected EXPLAIN with50,000 live keys, sparse/empty expired candidates, locking and cancellation in `backend/tests/integration/submission_cleanup_test.go` (FR-004,005; SC-003,004).
- [x] T005 Run backend quality gates/isolated database suite; record aggregate evidence in `quickstart.md`, prepare storage PR155 (SC-001–004 within storage scope).

## Phase4 — Lifecycle (issue156; not current PR)
- [ ] T006 [US2] Reuse the existing concrete store in `backend/internal/collection/service.go` and add service maintenance in `backend/internal/collection/submission_cleanup.go`; use shared window, positive batch100, safe logs, existing tracked background lifecycle and startup in `backend/cmd/vaultory-api/main.go` (FR-006,008).
- [ ] T007 [US2] Test startup/add trigger and failure isolation/shutdown behavior in `backend/tests/integration/submission_cleanup_lifecycle_test.go` (FR-006; SC-004).

## Phase5 — Full concurrency and closure (issue157)
- [ ] T008 [US1] Verify cleanup versus concurrent live retries and key reuse after expired metadata removal in `backend/tests/integration/submission_cleanup_concurrency_test.go` (FR-007; SC-002,004).
- [ ] T009 Complete parent106 gates and update `docs/deferred.md` only after lifecycle is delivered; reconcile evidence and project memory.

## Dependencies and execution

T001 → T002/T003 → T004/T005 → T006/T007 → T008/T009. Write failing storage tests before the implementation. Current implementation filter is T002–T005 only;155 does not complete106. No parallel database test packages: use-p1. Independent document review and unit tests can run separately; no agents required. Existing155/156/157 issues already track these slices; do not create duplicates.
