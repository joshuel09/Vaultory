# CSP resource audit — issue #139

Verified 2026-12-25 against the feature015 implementation merged in `e651a29` (PR159), using Next.js15.5.25, Node22 and Playwright1.63.0 Chromium. PR203 changes documentation/comments only; the response policy is unchanged.

## Method and scope

A disposable Compose project/database used the repository’s Go API, migrations, auth role and SMTP sink. Development used `frontend/Dockerfile.dev`; production replaced only the frontend with `frontend/Dockerfile` and removed its development bind/cache volumes. Both frontends used the same disposable backend/database. The developer stack and unrelated containers were untouched. This is local production-image verification, not a deployed TLS test.

Run the existing browser journeys in each mode, with one worker, no retries and traces:

```sh
npx playwright test tests/e2e/security-headers.spec.ts \
  --project=desktop --workers=1 --retries=0 --timeout=120000 \
  --trace=on --output=<disposable-mode-results>
```

The normal journey covers landing; sign-in, register, forgot/reset password and verification pages; actual registration; collection creation with uploaded photo preview; gallery, statistics, trash and edit pages. Separate tests reject an injected unnonced inline script, verify headers on page/auth/API responses and compare fresh page nonces.

Aggregate the normal journey’s Playwright trace network snapshots by resource type, scheme and origin. Read only numeric tag/attribute counts from captured HTML. Policy comparison replaces nonce values with a marker; no account details, cookies, URLs containing identifiers, raw nonce values, source bodies or traces belong in this report. Counts include repeated requests/elements, not unique assets. HMR connections are network entries, not document requests.

## Measured outcomes

| Measurement | Development | Production |
|---|---:|---:|
| Existing browser tests passed | 3/3 (17.2s) | 3/3 (11.2s) |
| Unexpected CSP violations, normal journey | 0 | 0 |
| Document requests / distinct nonces | 12 / 12 | 12 / 12 |
| Script requests | 63 | 110 |
| Stylesheet requests | 13 | 12 |
| Image requests | 7 | 7 |
| Fetch requests | 7 | 43 |
| HMR WebSocket connections | 12 | 0 |
| External-origin requests | 0 | 0 |
| Font requests | 0 | 0 |
| Blob/data image requests | 0 | 0 |
| Captured nonced inline script elements | 295 | 103 |
| Captured nonced external script elements | 70 | 115 |
| Captured inline style attributes | 13 | 13 |
| HSTS on measured document responses | 0/12 | 12/12 |

The browser assertions confirmed the injected unnonced script did not execute, produced a `script-src` violation, and left the page’s own scripts interactive in both modes. Normal-page console CSP event counts were also zero. Request counts differ with development tooling, chunking, prefetching and caches; they are observations, not performance comparisons.

The first cold development run exceeded the default30-second test limit while waiting for navigation/network idle: one journey timed out and the other two tests passed. That run was not accepted as successful verification. With the explicit120-second budget, all three tests passed without retries; production used the same budget.

## Directive reconciliation

| Directive | Evidence and conclusion |
|---|---|
| `script-src 'self' 'nonce-…' 'strict-dynamic'` | Initial framework scripts carry the response nonce; trusted scripts can load chunks under strict-dynamic. Fresh nonces, working pages and refused injected inline scripts were measured in both modes. Retain the existing nonce decision rather than allowing inline scripts generally. |
| Development-only `'unsafe-eval'` | Present only in measured development policies; absent in production. Development tooling/HMR worked. This audit does not claim a minimal-policy proof that every development allowance is necessary. |
| `style-src 'self' 'unsafe-inline'` | Stylesheets were same-origin. Captured inline attributes and `app/page.tsx`, `VaultPreview.tsx` and `GroupBreakdown.tsx` establish animation delays and chart widths; a script nonce does not authorize those style attributes. |
| `img-src 'self' blob: data:` | All observed image requests were same-origin. `ImagePicker.tsx` uploads first and renders the authorized `renditionUrl`; it does not currently use an object/data URL for previews. Blob/data remain original compatibility allowances, not measured requirements. Source comments now distinguish this. |
| `font-src 'self'` | No font downloads occurred. `app/globals.css` uses a system font stack; the old “self-hosted fonts” comment was inaccurate. This is a permitted source, not an observed download requirement. |
| `connect-src 'self'` | All fetches and development HMR sockets were same-origin. API/auth calls remain on the application origin; no additional connection origin was needed in these journeys. |
| Remaining directives | `default-src 'self'`, `object-src 'none'`, `base-uri 'self'`, `form-action 'self'` and `frame-ancestors 'none'` remained in both measured policies. The normal flows needed no exception. These journeys do not independently exercise every forbidden resource class. |

Production document responses carried `max-age=31536000; includeSubDomains`; development omitted HSTS. The existing header test also passed for auth and Go API responses through the application transport. Prior PR159’s standalone regression verifies exact generated502/forwarded header values and file-like HTML404 coverage; those are separate evidence, not new measurements in this audit.

## Limits and references

This focused audit uses desktop Chromium and the listed flows. It does not exhaust every UI state, browser engine, password-recovery email journey or external TLS deployment. PR159’s prior desktop/tablet/mobile run51511262136 passed445 with8 skipped; that historical result is not a replacement for these new mode-specific measurements. Raw fixture traces are disposable; only aggregate findings are retained.

- `frontend/lib/security-headers.ts`, `frontend/middleware.ts`, `frontend/next.config.ts`
- `frontend/tests/e2e/security-headers.spec.ts`, `frontend/tests/standalone/proxy-privacy.mjs`
- `frontend/components/collection/ImagePicker.tsx`, `GroupBreakdown.tsx`
- `frontend/components/landing/VaultPreview.tsx`, `frontend/app/page.tsx`, `frontend/app/globals.css`
- `specs/015-security-headers/spec.md`, `plan.md`, `tasks.md`
- [Issue139](https://github.com/joshuel09/Vaultory/issues/139), [PR159](https://github.com/joshuel09/Vaultory/pull/159)
