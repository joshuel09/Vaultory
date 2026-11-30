# Tasks: Security Headers on Every Response

- [ ] T001 `frontend/lib/security-headers.ts`: `contentSecurityPolicy(nonce, { dev })` and `staticSecurityHeaders({ production })` (FR-001, FR-003, FR-004)
- [ ] T002 [P] `frontend/tests/unit/security-headers.test.ts`: the policy's directives, the dev differences, HSTS only in production (FR-006)
- [ ] T003 `frontend/middleware.ts`: a fresh nonce per request on every page, the CSP on request and response; the vault redirect unchanged; the matcher skips static assets and the API (FR-001, FR-002)
- [ ] T004 `frontend/app/layout.tsx`: render per request, so every page carries its response's nonce
- [ ] T005 `frontend/next.config.ts`: `headers()` with the static headers on every path (FR-003, FR-004)
- [ ] T006 `backend/internal/transport/httpapi`: middleware setting frame, nosniff, referrer and `default-src 'none'; frame-ancestors 'none'` on every response; a test over each route kind (FR-005, FR-006)
- [ ] T007 Measure in a real browser against the running stack: every page, signed out and signed in, with no violation; an unmarked inline script refused; two loads with different nonces; the headers on page, auth, API and image responses, and no conflicting duplicates through the rewrite (FR-007, SC-001–SC-003)
- [ ] T008 [P] `frontend/tests/e2e/security-headers.spec.ts`: the headers on each response kind, and no violation on the main pages, so CI keeps them (FR-006)
- [ ] T009 Full gate: backend gofmt, vet, build, unit, integration, contract; frontend lint, typecheck, unit, build
