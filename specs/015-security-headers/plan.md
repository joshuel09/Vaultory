# Implementation Plan: Security Headers on Every Response

**Branch**: `101-security-headers` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

## Summary

The Next.js middleware, widened from vault pages to every page, generates a nonce per request and
sets the page CSP (`script-src 'self' 'nonce-…' 'strict-dynamic'`) on both the request — which is
how Next.js finds the nonce for its own scripts — and the response. The root layout reads the
request headers, so every page renders per request (a prerendered page cannot carry a fresh nonce).
`next.config.ts` `headers()` adds the static headers to every path: frame, nosniff, referrer,
permissions, and HSTS in production builds. The Go server gains a middleware with its own headers,
including an API CSP of `default-src 'none'; frame-ancestors 'none'`.

## Technical Context

**Language/Version**: TypeScript, Next.js 15 (middleware, `headers()`); Go 1.26 (`net/http` middleware)

**Testing**: Vitest (the policy builder); Go unit test (every route kind carries the headers); a real browser (local Chromium via Playwright) over every page, collecting `securitypolicyviolation` events and console CSP errors; a browser-suite spec that keeps the headers asserted in CI

**Constraints**: No change to what pages do; development keeps `'unsafe-eval'` for the framework's tooling and no HSTS

## Constitution Check

| Principle | Assessment |
|---|---|
| **I. Collector-First** | Nothing visible changes |
| **II. Architecture** | Each service sets its own headers; no new service |
| **IV. Security** | Directly: output-side XSS defence, framing, transport |
| **V. Simplicity** | One policy builder, one Go middleware |

**Gate**: passes.

## Source

```text
frontend/lib/security-headers.ts        (the CSP and the static headers, one place)
frontend/middleware.ts                  (nonce on every page; the vault redirect unchanged)
frontend/app/layout.tsx                 (render per request)
frontend/next.config.ts                 (static headers on every path)
backend/internal/transport/httpapi/     (security headers middleware)
frontend/tests/unit/security-headers.test.ts
backend/tests/unit or internal test     (headers on every route kind)
frontend/tests/e2e/security-headers.spec.ts
```

## Decisions

- **Nonce, not `'unsafe-inline'`** (clarification 1). `'strict-dynamic'` lets the framework's
  nonced loader start the chunks it needs without listing them.
- **Static headers in `next.config.ts`**, which also covers `/_next/static` and the Better Auth
  route; the CSP only on pages, from middleware, because it changes per request.
- **Duplicates through the rewrite**: Go's responses proxied through Next would otherwise carry
  both services' values; measured during implementation, and whichever the browser sees must be
  one coherent set.
