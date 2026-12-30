# Implementation Plan: Go API origin enforcement

Branch144-go-origin-enforcement; date2026-12-30; [spec](spec.md). Implement144 first;145 remains the complete runtime/browser matrix gate.

## Technical context and design

Go1.26/net/http with standard net/url/net/netip parsing. A small internal/origin package shares canonical parsing between startup configuration and request validation; no dependency or schema change. Its immutable Set is nonempty only after successful parsing. Config.Load requires VAULTORY_TRUSTED_ORIGINS; NewServer also refuses an unconfigured Set. No request Host inference.

Canonical origins normalize scheme/host case, IP identity and default ports. Reject non-ASCII/control/embedded whitespace, userinfo, paths/query/fragment, wildcard, missing/invalid host/port and zones. ASCII DNS labels use letters/digits/hyphens with normal length/edge rules; numeric IP spellings must parse as valid IP literals. No DNS lookup. Request outer HTTP space/tab can be trimmed.

The shared guard covers /api and /api/* except GET/HEAD/OPTIONS, before mux/session/body processing. Existing request logging/security headers remain outside it. Present Origin must be one trusted value; absent Origin permits only one exact same-origin metadata token. Known cross-site/same-site/none denies; unknown/unusable metadata is ignored. Empty trust cannot accept the fallback. Protected responses merge Vary; Vary:* remains semantically complete. Refusals return no-store and the specified generic invalid_origin403.

## Configuration/contract

Use one Compose YAML anchor per file for the effective public-origin set, shared by Go and Better Auth. Development retains current aliases/port interpolation; production includes the primary public URL plus the auth alias override (review144 corrected replacement semantics to match Better Auth’s implicit base-URL trust). Update direct-run examples and intentional contract-test fixtures; never fabricate headers in application proxy code. NewServer returns a configuration error instead of starting without trust.

Update all six OpenAPI write responses/optional source-header parameters before middleware code, then regenerate frontend types. Narrow no403 wording to ownership failures. Preserve401/private404/version409 and original request/response transport.

## Constitution gates

Pre/post-design PASS: Go owns enforcement, cookie/session authority untouched; explicit contract regenerated; no SQL/schema/money changes; static privacy-safe errors; no library added. New origin package is justified by two consumers and avoids duplicated validation/cyclic imports. No unrelated feature work.

## Files and stages

- research.md/data-model.md/contracts/maintenance.md/quickstart.md capture choices, configuration and verification.
- backend/internal/origin/: canonical Set and parser tests.
- backend/internal/config/config.go and config tests: required safe startup input.
- backend/internal/transport/httpapi/: middleware, server constructor, generic error and unit/direct contract coverage.
- backend/cmd/vaultory-api/main.go, Compose/config examples, README: wiring.
- backend/api/openapi.yaml and frontend/lib/types/api.ts: seam.

144 runs parser/config/signal/route tests, backend gates, isolated integration/contracts and Compose consistency checks.145 executes full matrix side-effect snapshots and built-proxy/browser journeys. Both slices are needed before102 closes.
