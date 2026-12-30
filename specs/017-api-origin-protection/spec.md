# Feature Specification: Protect API writes from cross-site requests

**Feature Branch**: `143-api-origin-policy`
**Created**: 2026-12-30
**Status**: Specified policy; enforcement144 and runtime verification145 pending
**Input**: Parent102 and subtask143: establish trusted-origin, missing-header and conflict behavior before changing middleware.

## User Scenarios & Testing

### User Story1 — Refuse forged changes (Priority:P1)

As a collector, I want another website to be unable to change my vault using my browser’s session.

**Independent Test**: Attempt every write with an untrusted, opaque, missing or ambiguous source; verify a uniform refusal and no collector-data, file, retry-metadata or audit mutation.

**Acceptance Scenarios**:
1. Given a valid session and foreign Origin, when any write is attempted, then it is refused even if metadata claims same-origin.
2. Given no Origin, when the single valid metadata signal says same-origin, then normal session/ownership checks continue; otherwise the write is refused.
3. Given an Origin matching the explicitly trusted app set, when known metadata contradicts it, then the write is refused.

### User Story2 — Preserve normal collection flows (Priority:P1)

As a collector, I want normal browser saves and uploads to continue through the application’s same-origin transport.

**Independent Test**: Run create/edit/delete/restore/permanent-delete/upload through the built frontend and direct Go test clients with valid source headers; verify the usual results.

**Acceptance Scenarios**:
1. Given accepted source signals, when a valid collector writes, then normal validation, versions, exact money, image ownership and idempotency remain authoritative in Go.
2. Given accepted source signals, when a resource is absent or belongs to another collector, then404 remains indistinguishable; missing session remains401.
3. Given ordinary read/navigation requests, when browsing, then existing read-only behavior is preserved.

### User Story3 — Configure a consistent trust boundary (Priority:P2)

As an operator, I want API and auth writes to use the same explicit public-app origin set without trusting client-supplied proxy host values.

**Independent Test**: Resolve development/production-shaped configuration with synthetic values and compare the canonical origin sets used by Go and Better Auth; invalid/empty Go configuration must fail startup safely.

### Edge Cases

Opaque null Origin; present-empty versus absent fields; multiple Origin fields/lists; malformed URLs; lookalike hosts; default/explicit ports; conflicting metadata; unknown future metadata; legacy clients; multipart writes; headers removed by intermediaries; direct versus proxied requests; unsupported routes/methods; missing sessions and private resources.

## Requirements

- **FR-001**: Protect every Go-owned API write before application body decoding, session/resource lookup or mutation. All methods except read-only GET/HEAD/OPTIONS are protected under /api; existing routing still decides whether an accepted method/path exists.
- **FR-002**: Compare a present Origin with an explicit canonical public-app origin set. Invalid, opaque, empty or multiple origins must be refused; metadata must never rescue them.
- **FR-003**: Only when Origin is absent may one valid exact same-origin metadata signal establish the source. Both signals unavailable must be refused. Known non-same-origin metadata vetoes a write even with trusted Origin; unusable/unknown metadata is ignored and cannot establish trust.
- **FR-004**: Refuse with a uniform403 and the existing error-envelope shape, without echoing input or revealing session/resource existence; no collector data, image bytes, retry metadata or audit record may be changed by the refused application operation.
- **FR-005**: Preserve Go session verification,401, private-resource404, versions/409, validation, idempotency and upload behavior after source acceptance. Source headers are not authentication.
- **FR-006**: Go and Better Auth must use the same effective canonical public-origin set. Empty/invalid Go trust configuration fails startup without logging its values. Never derive trust from request Host/Forwarded/X-Forwarded-*.
- **FR-007**: Preserve normal same-origin proxy signals without inventing them when absent. Retain transport streaming/cancellation/privacy behavior; auth remains on its own route with its own checks. No wildcard trust, new CORS permission or cookie weakening is introduced.
- **FR-008**: Define executable expectations for every current write, accepted/refused source case, configuration case and direct/built-proxy path; rejected-operation tests verify unchanged persistent/file state, not status alone.

### Key Entities

Trusted public origin: scheme/host/effective-port identity explicitly owned by this app. Source evidence: Origin plus optional fetch-site metadata. Source refusal: resource-independent precondition failure, distinct from ownership authorization.

## Success Criteria

- **SC-001**: All six current write operations pass the core matrix with403/no application mutation for every refused case.
- **SC-002**: Accepted direct/proxied flows preserve current outcomes, cookies, multipart bytes, exact values, version conflicts, idempotency and tenant isolation.
- **SC-003**: Development and production-shaped origin sets agree across services; invalid configurations cannot silently disable enforcement.
- **SC-004**: Regression coverage distinguishes absent/malformed/conflicting inputs and demonstrates that refused operations never reach application handlers.

## Assumptions, clarifications and scope

Issue102’s non-GET shorthand means state-changing operations: GET/HEAD/OPTIONS remain read-only and unchanged; no write may be hidden behind them. This preserves browsing/preflight behavior and matches the parent’s mutation-focused purpose. Exact signal precedence, normalization and matrix expectations are in [policy.md](policy.md) and [test-matrix.md](test-matrix.md).

Present Origin always requires validation. Known contradictory fetch-site metadata denies; unknown/unusable metadata is ignored, so trusted Origin can still suffice but missing Origin cannot gain permission from it. This is an intentional app policy, not a claim that all browser cases emit both headers. Legacy write clients must provide trusted Origin; no bypass is added for absent headers.

143 delivers specification/policy/matrix only. No runtime enforcement, configuration, API contract or generated type is changed here.144 must plan/tasks/analyze/implement this feature;145 provides runtime/browser verification. Parent102 stays open until both complete. No deployment origins or secrets have been inspected.
