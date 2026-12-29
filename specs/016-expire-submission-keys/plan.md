# Implementation Plan: Expire submission keys

**Branch**: `155-expired-submission-batches` | **Date**: 2026-12-28 | **Spec**: [spec.md](spec.md)

## Summary

Implement #155 first: one PostgreSQL bounded deletion operation and real integration/query-plan evidence. Reuse migration000006’s created_at index. #156 wires maintenance into the existing lifecycle; #157 verifies full lifecycle/concurrent-retry behavior. Parent106 and feature016 are incomplete until those follow-ups land.

## Technical Context

Go/pgx/PostgreSQL17; existing Store and idempotency window. No new dependency, HTTP contract, UI or schema change. PostgreSQL statement time and the same make_interval conversion as retry lookup determine expiry. Test on an isolated throwaway database with package serialization.

Performance goal: bounded eligible-row selection without scanning50,000 live keys. Busy expired rows may be skipped, so a backlog of locked expired entries can cost additional candidate traversal; this is not a universal constant-time claim.

## Constitution Check

Pre-design and post-design PASS: Go owns maintenance; monetary and collector data unchanged; no API seam change; existing versioned migration supplies the index; private row/key values are not returned or logged. This is internal cross-collector maintenance, like existing image/audit sweeps, not a collector-facing read. Deleting a child submission row cannot delete its collectible. No principle exception/new abstraction needed.

## Project Structure

- `backend/internal/store/postgres/submissions.go`: PurgeExpiredSubmissions(ctx,window,limit).
- `backend/tests/integration/submission_cleanup_test.go`: safety, locking, count, cancellation and actual-query EXPLAIN.
- `backend/tests/unit/submission_cleanup_test.go`: invalid arguments fail before database access.
- 156: service maintenance and startup/add lifecycle reuse Service’s existing concrete *postgres.Store.
- Later157: retry/concurrency lifecycle verification and deferred-item reconciliation.

## Phase0 — Research

See [research.md](research.md): existing indexed age lookup and expiry rule; no index migration needed. No unresolved technical clarification.

## Phase1 — Design

See [data-model.md](data-model.md), [contracts/maintenance.md](contracts/maintenance.md), [quickstart.md](quickstart.md). A single CTE selects oldest expired composite keys, LIMIT and FOR UPDATE SKIP LOCKED; DELETE joins both key columns. Return affected count/error. Reject nonpositive window/limit before querying.

Planned lifecycle batch100 uses the same service window; wiring must run outside save response critical work, track shutdown and use existing safe error logging. That design belongs to156, not current storage-only delivery.

## Implementation and verification

TDD for storage behavior, then full backend checks and make test in an isolated project. Trace the actual executed SQL for EXPLAIN ANALYZE/BUFFERS rather than testing a separately handwritten approximation. Roll back destructive EXPLAIN runs. Observe natural planner choices without disabling sequential scans. Record both sparse-expired and empty-expired results, index names and bounded selection rows without identifiers.

## Lifecycle slice156 — 2026-12-28

Implement T006/T007 using the existing concrete Store, atomic gates, background WaitGroup and RunFatal pattern. Run one100-row batch synchronously at startup before serving. After a committed new Add (not a refusal or replay), start at most one per-service submission-cleanup goroutine; overlapping activity is coalesced, not queued. A later eligible add can run the next batch. Image maintenance retains its own gate.

Both startup and activity calls use the service’s configured idempotencyWindow and a one-minute timeout. Post-add work uses WithoutCancel to survive request cancellation while retaining context values. Errors produce only the existing sanitized slog error attribute and static operation label; successes log positive counts only. A cleanup failure cannot change a committed Add result. WaitForBackground remains the reusable drain barrier after active request work has quiesced. A final StopBackground closes registration under the same mutex as WaitGroup.Add, then drains; main defers it before pool.Close on every return path. Both upload and submission jobs use this registration gate, so handlers outliving HTTP shutdown cannot register later maintenance.

Verify real startup using a subprocess and the isolated test database; verify post-add triggering, coalescing, request independence, drain waits and failure isolation using the actual Store plus deterministic pgx tracer barriers. Update storage fixtures so setup Add maintenance finishes before timestamps are aged. Broader cleanup/live-retry races and parent106 closure remain157.

## Concurrency/closure slice157 — 2026-12-29

Implement T008/T009 with no assumed production change. Hold the actual captured cleanup statement uncommitted, then complete live retries for two collectors and other cleanup batches while those expired rows remain locked. Verify original result identity, bounded disjoint deletion counts and unchanged collectible count. For expired-key reuse, remove only A’s expired key, preserve B’s live same-spelling key, and synchronize competing A adds at their submission INSERT boundary after fast lookup. Exactly one new generation may be created; all other retries must return it and the old collectible remains.

Use channels/transactions rather than timing sleeps for interleavings, bounded contexts and joined workers. Run full isolated backend suites and focused race tests. A negative control runs an unsafe expiry-predicate mutation only in an isolated export, never the working application tree. Close parent106/update the deferred item only after evidence satisfies all feature016 requirements; unrelated privacy and draft125 work remain open.
