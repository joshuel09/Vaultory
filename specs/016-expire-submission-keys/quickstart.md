# Verification

Use a uniquely named disposable Compose test project, not the developer database. `make test` supplies the isolated throwaway database/migrations and serializes database-sharing packages. The harness deletes fixture data; do not point its URL at a live database.

Run backend vet/build/unit and integration-tag vet, then `COMPOSE_PROJECT_NAME=<disposable-project> make test`. Focused tagged integration tests require that same isolated migrated test database.

Check mixed live/expired keys across collectors, positive batch bounds/repeats, unchanged parent data and live replay, locked-candidate deferral, cancellation and invalid arguments. For50,000 live keys, trace the actual Store statement and run rollback-protected EXPLAIN ANALYZE/BUFFERS for sparse and empty expiry. Retain aggregate index/row evidence only. Do not claim lifecycle completion before156/157.

## Measured storage evidence — 2026-12-28

The new tests failed against a no-op scaffold: four database tests and the invalid-argument unit test. After implementation, all passed against PostgreSQL17 in disposable project `vaultory-submission155`.

The50,001-live-key fixture also had8 expired keys before the initial3-row cleanup. EXPLAIN ANALYZE/BUFFERS captured the actual Store SQL and arguments. With expired candidates remaining, `collectible_submissions_created_idx` selected3 rows; with none, it selected0. Neither full plan contained a sequential scan of collectible_submissions. Index use was not forced. Destructive EXPLAIN runs were rolled back. These are fixture-specific plan observations, not a constant-time guarantee for every distribution or planner.

A frozen database transaction executes the same captured SQL with keys exactly at the cutoff and1 microsecond newer: only the cutoff key is removed. Additional tests verify mixed collectors/live replay, oldest-first batches2/2/0, unchanged collectible/image/audit data, deferred locked candidates and pre-canceled operation. Invalid arguments fail before database access.

`go vet ./...`, `go build ./...`, unit/internal tests and `go vet -tags integration ./...` passed. The normal backend-test container command passed the full unit/internal, integration and contract suites, with-p1 serialization and an isolated test database. No frontend code or schema changed; migration000006’s index is reused. Lifecycle156, broader concurrent retry157 and parent106 remain pending.

## Measured lifecycle evidence — issue156

Three lifecycle integration tests failed before wiring, then passed after it. A real API subprocess starts with105 expired keys and a non-default6-hour window, reaches the listener with5 expired keys remaining, then shuts down cleanly. It uses only the isolated test database and a temporary image directory; raw process output is withheld.

Deterministic pgx tracer barriers hold the first post-add cleanup. The committed save returns while maintenance is blocked; two more adds coalesce into that one100-row batch. WaitForBackground remains blocked until release. The work retains context values, survives request cancellation and has a one-minute deadline. Refusals and live replays do not start jobs; a later new add starts the next batch and removes the remaining5 keys.

A real database delete trigger raises a synthetic private error. The collectible still commits; maintenance leaves the expired row intact and emits only the safe static operation/SQLSTATE diagnostic, with neither error text nor private key/title. Contract harness teardown now closes HTTP work and drains jobs; storage fixtures finish setup maintenance before aging metadata.

Backend vet/build/unit/internal/integration-tag checks, the full isolated integration/contract suites and focused `-race` lifecycle tests passed. Broader simultaneous cleanup/live retries, expired-key reuse and parent106 closure remain157. WaitForBackground is a barrier used after request work quiesces, not a permanent closed-job queue; coalesced activity is not queued for an extra pass.

Final-stop self-review found that a wait-only final drain allowed late handlers to register more work. A fourth lifecycle regression failed against that wait-only behavior. StopBackground now closes registration and WaitGroup.Add under one mutex before waiting, covering both image and submission jobs. Main defers the final stop before pool.Close on every return path; the reusable WaitForBackground remains available between active phases. The regression verifies blocked-work draining, unchanged late save results and no late maintenance registration. All four focused tests pass under the race detector; full backend suites passed again after this correction. This models late service calls rather than a live HTTP20-second shutdown-timeout experiment.

## Final concurrency and feature verification — issue157, 2026-12-29

The actual captured cleanup SQL reserves/deletes2 expired rows in an uncommitted transaction. While that transaction remains open,8 live retries across two collectors preserve their original IDs/names and2 other workers each remove a disjoint batch of2. After held commit, exactly6 expired metadata records are gone; both original collectibles and live keys remain. This guarantees overlap rather than relying on worker scheduling.

For reclaimed-key reuse, only collectorA’s expired metadata is deleted. Eight A adds compete; a pgx insert barrier proves at least2 transactions passed missing-key lookup before either records its submission. Cleanup runs during that overlap. Exactly1 new collectible is created and7 calls replay it; the old collectible and collectorB’s same-spelling live key/original data remain. This permits a new generation after reclamation, not duplicate creation inside a live window. It does not promise immediate reuse before expired metadata is removed.

Both tests pass. An isolated export with the expiry eligibility predicate deliberately disabled fails both tests, including detection of changed live retry results. The mutation never touched the working application tree; the negative-control stack/export were removed. Full backend vet/build/unit/internal/integration-tag and isolated database/contract suites passed. All10 submission storage/lifecycle/concurrency tests passed under the race detector. No production logic change was needed for157.

| Requirement | Final evidence |
|---|---|
| FR-001,008 | Same inverse cutoff; frozen transaction cutoff/+1microsecond check; invalid arguments fail before DB access |
| FR-002,005 | Repeated bounded batches and actual-query natural EXPLAIN at50,001 live keys with sparse/empty eligibility |
| FR-003 | Parent/image/audit preservation; original collectible survives metadata reclamation; collector-local result checks |
| FR-004 | Locked candidate deferral, overlapping disjoint cleanup, canceled operation, injected failure and final-stop race tests |
| FR-006 | Real startup subprocess, configured6-hour window,100-row batch, async coalescing/deadline/context and safe failure diagnostics |
| FR-007 | Eight live retries during uncommitted cleanup; deterministic competing insertion after key reclamation; cross-collector key isolation |

SC-001–004 are covered by the combined storage, lifecycle and concurrency suites. The completed item is removed from docs/deferred.md; final PR closes157 and parent106 only after required CI/review checks. Existing limits remain: fixture-specific query plans are not universal performance guarantees; late shutdown is modeled rather than a live HTTP-timeout experiment; unrelated log/privacy/retention work is not certified here.
