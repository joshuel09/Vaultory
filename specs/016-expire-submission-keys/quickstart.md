# Verification

Use a uniquely named disposable Compose test project, not the developer database. `make test` supplies the isolated throwaway database/migrations and serializes database-sharing packages. The harness deletes fixture data; do not point its URL at a live database.

Run backend vet/build/unit and integration-tag vet, then `COMPOSE_PROJECT_NAME=<disposable-project> make test`. Focused tagged integration tests require that same isolated migrated test database.

Check mixed live/expired keys across collectors, positive batch bounds/repeats, unchanged parent data and live replay, locked-candidate deferral, cancellation and invalid arguments. For50,000 live keys, trace the actual Store statement and run rollback-protected EXPLAIN ANALYZE/BUFFERS for sparse and empty expiry. Retain aggregate index/row evidence only. Do not claim lifecycle completion before156/157.

## Measured storage evidence — 2026-12-28

The new tests failed against a no-op scaffold: four database tests and the invalid-argument unit test. After implementation, all passed against PostgreSQL17 in disposable project `vaultory-submission155`.

The50,001-live-key fixture also had8 expired keys before the initial3-row cleanup. EXPLAIN ANALYZE/BUFFERS captured the actual Store SQL and arguments. With expired candidates remaining, `collectible_submissions_created_idx` selected3 rows; with none, it selected0. Neither full plan contained a sequential scan of collectible_submissions. Index use was not forced. Destructive EXPLAIN runs were rolled back. These are fixture-specific plan observations, not a constant-time guarantee for every distribution or planner.

A frozen database transaction executes the same captured SQL with keys exactly at the cutoff and1 microsecond newer: only the cutoff key is removed. Additional tests verify mixed collectors/live replay, oldest-first batches2/2/0, unchanged collectible/image/audit data, deferred locked candidates and pre-canceled operation. Invalid arguments fail before database access.

`go vet ./...`, `go build ./...`, unit/internal tests and `go vet -tags integration ./...` passed. The normal backend-test container command passed the full unit/internal, integration and contract suites, with-p1 serialization and an isolated test database. No frontend code or schema changed; migration000006’s index is reused. Lifecycle156, broader concurrent retry157 and parent106 remain pending.
