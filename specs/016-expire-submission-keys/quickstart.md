# Verification

Use a uniquely named disposable Compose test project, not the developer database. `make test` supplies the isolated throwaway database/migrations and serializes database-sharing packages. The harness deletes fixture data; do not point its URL at a live database.

Run backend vet/build/unit and integration-tag vet, then `COMPOSE_PROJECT_NAME=<disposable-project> make test`. Focused tagged integration tests require that same isolated migrated test database.

Check mixed live/expired keys across collectors, positive batch bounds/repeats, unchanged parent data and live replay, locked-candidate deferral, cancellation and invalid arguments. For50,000 live keys, trace the actual Store statement and run rollback-protected EXPLAIN ANALYZE/BUFFERS for sparse and empty expiry. Retain aggregate index/row evidence only. Do not claim lifecycle completion before156/157.
