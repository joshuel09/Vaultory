# Implementation plan: durable upload admission

Branch147-durable-upload-admission;2027-01-02; [spec](spec.md).147 implements the backend/contract;148 retains UI/recovery/full-browser scope.

## Technical context and design

Go application/service, pgx/PostgreSQL, existing Next proxy and generated OpenAPI types; no new dependency or external service. Service owns fixed20/900s policy. Store accepts validated policy parameters to atomically persist admission; HTTP invokes service after source/session verification but before FormFile or image processing. Existing UploadImage remains the admitted content-processing path; production caller is handleUploadImage only. Future upload entrypoints must perform admission too.

Migration015 adds upload_admissions(id bigint identity, collector_id FK, admitted_at timestamptz) and collector/time plus global time/id indexes. Existing collector row is the per-account lock anchor: SELECT id WHERE id=collector FOR NO KEY UPDATE serializes even first use without a new counter-row race and permits FK key-share locks. Default read-committed transaction; after lock acquisition, one statement captures clock_timestamp and counts/mins active entries from the same statement snapshot. This avoids stale transaction-start time and a cleanup race between clock capture and counting. Production never takes a client/instance timestamp.

If count<20 insert one admission with captured time and commit before returning permission. Otherwise rollback read-only decision and return positive ceiling seconds until earliest expiry. No automatic retry or refund on uncertain commit; fail closed. A private storage helper permits a fixed time only in package-local integration tests, not HTTP/config or the exported production admission method.

Expired metadata: global100-row SKIP LOCKED cleanup at startup and coalesced after committed admissions (including ones whose subsequent image fails), one-minute context bound, beginBackground/StopBackground lifecycle. Expired predicates use database time and cannot reclaim active admissions. No job after quota refusal or unknown commit. Cleanup failure logs static sanitized diagnostics and never invalidates committed admission.

## Contract and scope

Bump live OpenAPI to0.7.0, define429/503 file errors/no-store/Retry-After, clarify no-image-persistence versus durable admitted attempts and regenerate types before implementation. Generic503 on admission errors never logs raw storage causes. Quota exceptions retain source/security headers. Other routes unchanged. No UI behavior fix in147;148 handles picker preservation and Retry-After propagation.

## Constitution gates

Pre/post-design PASS: Go authoritative, collector predicates and privacy preserved; exact money/version/ownership unchanged; contract-first types; reversible migration; isolated real-database tests, no new dependency. Database lock is scoped to one collector, not global.20/15min remains an unmeasured selected default, not global/concurrent-decoder protection.

## Files and verification

Store upload_admissions.go and tagged package-local tests; collection/upload_admission.go/service.go; transport/images.go/errors.go; cmd startup; migration015; API/types and disposable test command. Real100-request/two-store race, independent collectors, reconstructed store, exact/staggered expiry, cancellation/rollback and bounded cleanup tests. Contract tests prove pre-body refusal, failure counting,429/503 privacy, source/session ordering and unchanged image state. Run backend gates/full isolated suites, migrations up/down/up, frontend generation/lint/types/tests/build/standalone.148 executes remaining UI/proxy/browser recovery matrix before103 closes.
