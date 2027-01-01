# Upload admission policy — design146

Status: selected design for103; not implemented. Baseline50da3ac. The numeric default is an explicit unmeasured design assumption, not observed collector demand or a user-specified threshold.

## Confirmed baseline

The source guard and session resolver run before the image handler. The handler calls FormFile before Service.UploadImage; UploadImage decodes, derives renditions, stores files and inserts an image row, then schedules a coalesced sweep after success. There is no upload-rate admission operation or429 response. The frontend posts FormData and renders API errors; its obvious-size/type courtesy check can stop a request before it reaches Go. Such local refusals spend no server allowance. See sources.md.

## Selected interval and identity

Limit N=20 per W=900 seconds. At shared authoritative decision time t, active admissions have timestamps in (t-W,t]. An admission at s stops counting exactly at s+W; do not use calendar buckets or a midnight reset. All sessions/devices of the verified collector share this set. No IP/header/body/query identity or client timestamp selects a bucket. Instances must share the policy and durable authority; process-local clocks/counters cannot be the sole authority. The operational assumption is a trustworthy, nondecreasing authoritative decision clock during an interval; caller/instance clock skew is covered, arbitrary corruption or time travel of that shared authority is not a new guarantee of this feature.

A reservation must be serialized atomically with the eligibility check, including concurrent first use. In a frozen-time100-request race against an empty account exactly20 commit and80 are limited, regardless of which instance handles them. Different collectors are independent. This does not promise completion ordering, global fairness or a limit on concurrent decoders; up to20 initial requests can be admitted together.

## Order and accounting

1. Existing source protection remains first, then Go verifies the session/collector. A403/401 at these stages charges nobody.
2. Go asks its application service for durable admission before FormFile/multipart reading, image decoding/rendition work, file writes or image persistence. Transport must not own a separate quota rule. Existing network/body limits still apply; this guarantee concerns application content processing, not bytes already buffered by HTTP infrastructure.
3. Admission checks and commits one place, or refuses. The admission transaction completes before content processing; a successful image transaction must not be the only evidence of an attempt.
4. Every committed admission counts until expiry, even for malformed multipart/missing file, oversized or unsupported content, decode/storage failure, cancellation, lost response or a crash after commit. No refund. Identical-file retries and caller-supplied retry keys do not deduplicate upload admissions.
5. A confirmed rollback/no commit spends no place. If commit outcome is uncertain, fail closed without decoding; any reservation that actually committed still counts. Do not guess that an error entitles a refund or re-run admission invisibly inside the same attempt.
6. A429 decision inserts no admission, does not decode or mutate image/collection/audit/file state, and does not schedule upload-success maintenance. Expiry maintenance may run separately but cannot remove active admissions. Already-admitted work may finish after its admission expires and is never retroactively cancelled for quota reasons.

After admission, current400/413/415/500 image behavior remains; those failures count. Admission unavailability takes precedence over parsing an invalid body; exhausted allowance likewise returns429 without examining it. Existing cleanup for an admitted image failure is preserved, not expanded into a new universal filesystem-rollback guarantee.

## Proposed transport contract for147

Only POST /api/images changes. Do not edit the live OpenAPI document or generated types in146.147 must change backend/api/openapi.yaml first, bump its version, regenerate frontend/lib/types/api.ts, and keep frontend aliases derived from it.

Quota refusal: HTTP429, Cache-Control:no-store and Retry-After as delay-seconds. Reuse ErrorResponse:

```json
{"error":{"code":"upload_rate_limited","message":"Too many image uploads. Please wait and try again.","fields":[{"field":"file","code":"upload_rate_limited","message":"You have reached the image upload limit. Wait before trying again."}]}}
```

Retry-After = max(1, ceil((oldest active admission time +900s - decision time)/1s)). Compute it from the same authoritative decision as the refusal. Do not expose raw timestamps, counts, identifiers, file details or another collector's state. Waiting is a hint: another device may use the next place before this caller retries. No429 is returned once a place is already available at the decision instant.

Admission storage/decision unavailable: HTTP503, Cache-Control:no-store, code upload_limit_unavailable, top-level message `Image uploads are temporarily unavailable. Please try again.`, file-field code upload_limit_unavailable and message `Please try uploading the image again later.` No invented Retry-After, internal diagnostic or content processing. An uncertain commit may have consumed a place as above. If the connection is gone, durable accounting still applies even though no HTTP response can be delivered.

Both responses retain API security headers and source Vary semantics. They are account-local service outcomes, never resource-existence signals.401/403/private404 semantics elsewhere stay intact. The proxy must forward response/error/header information without fabricating source or quota decisions; auth routing stays with Better Auth.

## UI recovery148

Use the generated contract, existing file-field/alert mechanism and a Retry-After hint if available; do not hardcode a client-side quota counter. Preserve entered values and current linked photograph. No automatic upload retry, hidden polling, mandatory countdown or new settings screen. The collector can still save a valid collectible without a new image. A manual retry is evaluated anew by Go. Browser and independent-collector tests must prove recovery and separation, not merely display a message.

## Persistence, privacy and delivery

147 must use reversible migrations for any durable metadata. Store only verified collector linkage, decision time and any minimal internal admission identity needed for atomicity; no raw request/image/client identity data. Active-window records survive restart. Expired records may be removed once outside the interval by bounded maintenance that does not require the same collector to return; no permanent upload-attempt history is requested. Plan the maintenance trigger/batch/timeout with existing patterns, without adding a new always-on service by default.

An image upload may now leave admission metadata even when it leaves no image.147 must narrow existing “a refused upload stores nothing” OpenAPI/service comments to distinguish image persistence from durable attempt accounting. Do not erase current abandoned-image cleanup or submission idempotency behavior.

This is an application admission policy, not a deployment-wide resource guarantee. Mixed releases that include unguarded upload instances are not a compliant rollout; all serving instances need the same policy/state before claiming enforcement. Public rollout, traffic measurements and threshold tuning are separate from this specification. Parent103 remains open until147 and148 evidence is complete; docs/deferred.md must not say the limiter is built before then.
