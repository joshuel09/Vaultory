# Feature Specification: Expire submission keys

**Feature Branch**: `155-expired-submission-batches`
**Created**: 2026-12-28
**Status**: Implemented and verified under #155/#156/#157; final PR tracks current-head CI and merge
**Input**: Issue106: reclaim expired submission keys in bounded maintenance without weakening feature001 FR-047.

## User Scenarios & Testing

### User Story 1 — Keep retries safe while reclaiming old keys (Priority: P1)

As a collector, I want a retry during the configured window to return my original collectible, while expired retry metadata can be discarded without deleting my collection.

**Independent Test**: Seed expired and live keys for two collectors, run one maintenance batch, verify only expired metadata disappeared and a live retry returns its original result.

**Acceptance Scenarios**:
1. Given live and expired keys, when one batch runs, then live keys, collectibles, photographs and audit events are unchanged.
2. Given more expired keys than the batch allowance, when one batch runs, then at most that allowance is removed and later calls can drain the remainder.
3. Given a live key for a collector, when retried during maintenance, then the original result is preserved rather than duplicated.

### User Story 2 — Maintain a growing vault without blocking saves (Priority: P2)

As an operator, I want bounded maintenance that does not traverse every live key or hold up collector operations.

**Independent Test**: Measure work with50,000 live keys and a small expired set, including an empty expired set; busy candidates may be deferred.

**Acceptance Scenarios**:
1. Given busy expired keys, when maintenance runs, then other eligible keys can be reclaimed without waiting on those keys.
2. Given maintenance failure, when a collector saves, then the save result is unaffected and only safe operational diagnostics are recorded.

### Edge Cases

Empty backlog; exactly-at-cutoff keys; nonpositive window/batch arguments; overlapping workers; canceled maintenance; metadata for multiple collectors; a retry racing a cutoff. Maintenance may defer a busy candidate and process it later. No promise is made that an expired key is immediately reusable before maintenance removes it.

## Requirements

- **FR-001**: Remove only keys outside the configured idempotency window, using the same time basis/precision and inverse comparison as existing retry lookup: a key at the cutoff is expired.
- **FR-002**: A call removes at most its positive batch allowance, oldest eligible entries first, returns its removal count, and can be repeated safely.
- **FR-003**: Preserve all live keys, collectibles, images and audit events; maintenance exposes no collector content or key values.
- **FR-004**: Overlapping maintenance calls must not count the same removal twice; busy candidates may be skipped. Failed/canceled work must not corrupt metadata.
- **FR-005**: Eligibility discovery must avoid traversing the entire live-key history, including when no key qualifies.
- **FR-006**: Run bounded cleanup at startup and after successful additions, without a ticker; maintenance failure must not change a collector’s save response.
- **FR-007**: Preserve feature001 FR-047 live retries and per-collector key isolation during cleanup and concurrent saves.
- **FR-008**: Nonpositive window/batch inputs fail closed without removing keys.

### Key Entities

Submission key: collector identity, retry key, original collectible reference and creation time. The configured window determines eligibility. A batch is a bounded maintenance invocation, not a change to collectible ownership.

## Success Criteria

- **SC-001**: A fixture with live/expired keys for two collectors loses only the allowed expired subset; all collection/image/audit data remains intact.
- **SC-002**: Repeated batches drain expired metadata while live retries retain the same original collectible and no duplicate is created.
- **SC-003**: With50,000 live keys, both sparse-expired and empty-expired measurements demonstrate that eligibility work does not traverse all live entries.
- **SC-004**: Busy-key, overlapping-worker and canceled-operation checks preserve counts and data; maintenance failure leaves save outcomes unchanged.

## Assumptions and boundaries

The existing configured positive window is authoritative; this feature does not shorten it. Cleanup is internal maintenance with no new public endpoint or UI. Deleting retry metadata never deletes a collectible. #155 delivers the database operation/evidence, #156 lifecycle wiring, and #157 broader lifecycle/concurrent-retry verification. Parent106 remains incomplete until all are delivered.

## Clarifications — 2026-12-28

No stakeholder clarification was needed: issue106 supplies scheduling and FR-047 constraints; existing lookup defines the cutoff. Busy-key deferral, fail-closed arguments and staged delivery are explicit above. Batch size for lifecycle wiring is a bounded internal choice recorded in the plan.
