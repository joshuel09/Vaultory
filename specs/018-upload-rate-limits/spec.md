# Feature Specification: Bound per-collector image upload attempts

**Feature Branch**: `146-specify-upload-limits`
**Created**: 2027-01-01
**Status**: Specified design; enforcement147 and recovery verification148 pending
**Input**: Parent103 / subtask146: define a durable per-collector upload window, threshold, failure counting and safe recovery contract before implementation.

## User Scenarios & Testing

### User Story1 — Keep uploads available to other collectors (Priority:P1)

As a collector, I want one account's rapid image uploads to be bounded without spending another account's allowance.

**Why this priority**: Image processing is expensive; a limit that resets with each service restart does not reliably bound one account's attempts.

**Independent Test**: Start100 simultaneous qualifying requests for one collector at a fixed instant with an unused allowance. Exactly20 are admitted and80 are limited. A different collector retains20 available places. Repeat across independent service instances and after restart.

**Acceptance Scenarios**:
1. Given fewer than20 admissions in the preceding15 minutes, when a qualifying upload starts, then one place is reserved before examining the submitted image.
2. Given20 active admissions, when another upload arrives, then it is temporarily refused without image decoding, image storage, collection mutation or new admission.
3. Given concurrent requests or restarted instances sharing the same allowance, when they decide admission, then they collectively obey the same rolling limit; the first request for an account has the same guarantee.

### User Story2 — Understand a temporary refusal (Priority:P1)

As a collector, I want an accessible explanation beside the photograph control and a useful retry hint while keeping my form and existing photograph.

**Why this priority**: A temporary limit must not look like a broken image or discard a partially entered collectible.

**Independent Test**: Exhaust an allowance, attempt a replacement photograph, verify the message and preserved form/current image, wait until a place expires without further account activity, and retry successfully.

**Acceptance Scenarios**:
1. Given a quota refusal, when the photograph control renders it, then it identifies the file field, explains the temporary limit, and does not expose private request or account details.
2. Given the earliest active admission expires, when the collector retries with no intervening account activity, then an available place can be reserved. A retry hint is an estimate, not a promise against other concurrent requests by the same account.
3. Given a refused photograph, when saving the collectible is otherwise valid, then the existing ability to save without a new photograph remains available.

### User Story3 — Count expensive attempts consistently (Priority:P2)

As an operator, I want failed or interrupted admitted attempts to use the same allowance as successful ones, so malformed images cannot bypass the bound.

**Independent Test**: Admit invalid, oversized, failed-storage and interrupted requests; verify each committed admission still counts. Requests refused before admission do not spend a place.

**Acceptance Scenarios**:
1. Given an admission commits, when parsing, validation, storage or delivery later fails, then that place remains spent until expiry; it is not refunded.
2. Given unverified identity or refused source evidence, when a request arrives, then it never charges any collector.
3. Given admission cannot be established reliably, when the service handles the request, then image processing does not begin and a safe temporary-unavailability response is returned if a response can still be sent.

### Edge Cases

Exactly20 admissions; exact rolling-window boundary; simultaneous first use; multiple sessions/devices for one account; another collector; restart/multiple instances; malformed or missing multipart file; oversized/unsupported image; cancellation before versus after commit; uncertain commit outcome; storage failure; repeated identical uploads; client/instance clock skew; expired bookkeeping; absent/forged identity/source; proxy transport and accessible retry feedback.

## Requirements

### Functional Requirements

- **FR-001**: Initially allow at most20 committed upload admissions per collector in any rolling15-minute interval. The shared authoritative decision time, not client time or instance-local state, determines membership.
- **FR-002**: Atomically reserve one place before examining multipart/image contents; all simultaneous first-use and subsequent requests across instances must obey the same allowance.
- **FR-003**: Preserve active admissions across restarts and use one account allowance across sessions/devices, independent of every other collector.
- **FR-004**: Only verified identity and accepted source evidence may reach admission. Client-asserted ownership, addresses or clock values must not choose whose allowance is charged or when it expires.
- **FR-005**: Count every committed admission once, including malformed/oversized/unsupported uploads, processing/storage failure and disconnection. Retries are new requests, not deduplicated uploads. No failure-triggered refund is permitted.
- **FR-006**: A quota refusal must create no admission and perform no image decoding, file write, image/collection mutation or collection audit change. Existing image/collection data remains unchanged.
- **FR-007**: A quota refusal must provide a stable, safe file-field error and an integer retry delay based on the earliest active expiry. Admission-state failure must refuse processing safely; it must not silently allow an upload.
- **FR-008**: Preserve existing source/session/ownership, image-size/type, exact-money, collectible-version and submission behavior. Other routes, rendition reads and already-admitted work are not limited by this feature.
- **FR-009**: Show accessible temporary-limit/unavailability feedback without losing form values/current photograph. Do not automatically retry uploads or treat a client countdown as authority.
- **FR-010**: Store only the collector association and minimal admission bookkeeping; never image content, file names, addresses, cookies or submitted private text in quota records/errors/logs. Expired records must be reclaimable in bounded maintenance without the affected collector returning, while active admissions remain intact.

### Key Entities

- **Upload allowance**: One collector's maximum20 admissions in the active rolling15-minute interval.
- **Admission**: A durable decision with a trusted decision time; it represents an attempt, not image ownership or success.
- **Temporary refusal**: A file-field explanation with a retry estimate, or safe unavailability when admission cannot be established.

## Success Criteria

- **SC-001**: At a fixed decision instant,100 concurrent qualifying attempts from an unused account yield exactly20 admissions and80 temporary-limit refusals, including across two instances and first use; another account still obtains20 admissions.
- **SC-002**: Restarting services loses no active admission. At the exact expiry boundary a place becomes available; immediately before it the exhausted account remains limited. Exercise staggered as well as simultaneous admissions.
- **SC-003**: Every refused-before-admission case has zero new admissions and unchanged image/collection rows/files; every committed admitted failure consumes exactly one place. No refused call reaches content parsing/processing/storage.
- **SC-004**: Collectors on desktop/tablet/mobile can understand a field-level limit, retain their form/current photograph, and successfully retry after genuine recovery; existing valid collection journeys remain passing.

## Assumptions and Scope

20 attempts per15 minutes is a selected initial operational default, not a measured capacity claim or a value supplied by the parent issue. It bounds attempts, not simultaneous decoders, total storage, network bandwidth, global load or account creation. There is no automatic tuning or runtime policy-setting endpoint in this feature. A later change needs an explicit policy/evidence update.

All serving instances must use the same policy and shared durable state. Client time is ignored; expiry does not depend on a request completing. Protocol/boundary details and selected failure rules are in [policy.md](policy.md); the [test matrix](test-matrix.md) defines future evidence, not executed tests.

146 delivers the specification only.147 must plan/tasks/analyze before implementing durable admission, reversible persistence and the generated interface contract;148 delivers accessible recovery and runtime/browser evidence. Parent103 and the deferred entry remain pending until both are verified. No live limiter, migration, OpenAPI/type change or public-deployment protection is delivered here.
