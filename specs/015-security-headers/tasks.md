# Tasks: Security Headers on Every Response

- [X] T001 `frontend/lib/security-headers.ts`: `contentSecurityPolicy(nonce, { dev })` and `staticSecurityHeaders({ production })` (FR-001, FR-003, FR-004)
- [X] T002 [P] `frontend/tests/unit/security-headers.test.ts`: the policy's directives, the dev differences, HSTS only in production (FR-006)
- [X] T003 `frontend/middleware.ts`: a fresh nonce per request on every page, the CSP on request and response; the vault redirect unchanged; the matcher skips static assets and the API (FR-001, FR-002)
- [X] T004 `frontend/app/layout.tsx`: render per request, so every page carries its response's nonce
- [X] T005 `frontend/next.config.ts`: `headers()` with the static headers on every path (FR-003, FR-004)
- [X] T006 `backend/internal/transport/httpapi`: middleware setting frame, nosniff, referrer and `default-src 'none'; frame-ancestors 'none'` on every response; a test over each route kind (FR-005, FR-006)
- [X] T007 Measure in a real browser against the running stack: every page, signed out and signed in, with no violation; an unmarked inline script refused; two loads with different nonces; the headers on page, auth, API and image responses, and no conflicting duplicates through the rewrite (FR-007, SC-001–SC-003)
- [X] T008 [P] `frontend/tests/e2e/security-headers.spec.ts`: the headers on each response kind, and no violation on the main pages, so CI keeps them (FR-006)
- [X] T009 Full gate: backend gofmt, vet, build, unit, integration, contract; frontend lint, typecheck, unit, build

## As run

**T009** (2026-12-09, after merging `main`; Go 1.26.10, PostgreSQL 17.6, Node 22): backend gofmt, vet (± integration tag), build, unit, integration and contract pass; frontend lint, typecheck, unit (166) and build pass. Every page now renders per request. With the Go middleware removed, the new contract test fails 14 checks.

**T007**, the built frontend, the Go API, PostgreSQL and an SMTP sink, locally:

- Pages, the Better Auth endpoint and `/_next/static` carry frame, nosniff, referrer and permissions rules, and HSTS (a production build). Pages carry the CSP with a nonce; two loads had different nonces.
- The API, directly on its port and proxied through the frontend, carries its own four headers once each — no duplicates through the rewrite. Proxied API responses carry no HSTS: the frontend's `headers()` is not applied to a proxied response. HSTS is remembered per host, so pages and assets on the same host already set it; recorded rather than worked around.
- `tests/e2e/security-headers.spec.ts` in local Chromium (desktop): every page signed out and signed in, including adding a collectible with a photograph previewed from the file and opening its edit screen, reported 0 violations; a script injected into the sign-in page's HTML without the nonce did not run and was reported against `script-src`, while the page's own scripts still worked. The mobile project needs WebKit, not installed here; the browser CI job runs all three.


## Integration review after the API transport change

The original rewrite-specific T007 observations above describe the earlier branch.
Current main uses an application API route. The integrated configuration preserves
that transport and its privacy guards, adds data CSP to all frontend API responses
(including auth/gateway failures), and retains production HSTS on those responses.
The built-standalone test now checks exact header values on both forwarded Go-style
responses and generated502s, so duplicate/coalesced headers fail verification.
A middleware route-boundary regression reproduced the unintended `/collectionish`
redirect and is fixed; only `/collection` and its slash-delimited descendants use
the vault redirect. Full current-head verification is recorded in the PR.

A built-server regression also reproduced a missing nonce CSP on a file-like
HTML404 (`/missing-security-fixture.svg`). Middleware exclusions now use API and
framework route boundaries instead of arbitrary filename suffixes; public URLs
that turn into HTML404s receive the page policy. The standalone check covers this
case alongside exact API/security header values.
