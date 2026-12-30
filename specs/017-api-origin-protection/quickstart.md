# Verification plan

First run new parser/config/header/route tests against missing or disabled enforcement to show rejection behavior is meaningful; use only synthetic values. Run backend vet/build/unit/internal/integration-tag checks and full isolated integration/contracts. No direct harness may silently mask intentional absent-header cases: use raw clients for refusals.

Resolve development and production-shaped Compose with synthetic values and compare Go/Better Auth origin sets. Include port overrides and multi-origin production override; print only pass/fail, not environment values. Validate OpenAPI generation and all six403/header entries. Frontend lint/types/unit/build and standalone proxy check protect the unchanged transport seam.

144 evidence covers implemented guard/startup/contract behavior.145 must record every matrix row, persistent/file unchanged-state checks and built-stack/browser results before parent102 closes. Do not point integration fixtures at a live database or copy raw logs/credentials into evidence.

## Verified implementation evidence — 2026-12-30, issue144 / PR212

- Parser/config tests first failed on the stub and absent configuration handling, then passed after implementation. Header tests cover accepted/invalid/duplicate/contradictory/unusable signals, zero configuration, safe methods, API boundaries and pre-body refusal; all six routed writes refuse before the counting session resolver. Raw HTTP contract clients confirm generic403 with and without a real fixture session and normal401 after source acceptance.
- Backend vet/build, internal/unit tests, integration-tag vet, focused origin/transport race tests pass. The complete backend integration/contract suites pass against the isolated `vaultory-origin144` Compose test database, including the new raw-client contract test.
- OpenAPI types regenerated successfully; all six writes declare source headers and403. Frontend lint, both TypeScript checks, all225 unit tests, production build and standalone built-proxy privacy/streaming checks pass. Existing frontend tests emit nested-form/jsdom warnings; they still pass and are outside this source-guard change.
- Synthetic Compose configurations agree between Go and Better Auth for development default/overridden port and production public-origin/multiple-origin override cases. No deployment values inspected.
- No schema, dependency, auth cookie, CORS or proxy source-synthesis changes. This evidence does not execute the complete41-row matrix or database/file snapshots: T007/T008 and parent102 closure remain issue145.

Self-review found three legacy Playwright APIRequestContext writes (seeding and two upload checks) lacking source headers. They now explicitly send the configured app origin, reusing the registration helper’s origin; global browser headers/proxy behavior are unchanged. An isolated source export with the guard bypassed fails the focused signal/route tests, confirming the tests detect absent enforcement.

CodeRabbit’s three verified findings were corrected: OpenAPI bumped to0.6.0 and types regenerated; README exports auth origins in Shell2; production always includes the primary public origin plus aliases. An alias-only Compose override regression first failed the primary-origin assertion, then all five development/production configurations passed. Better Auth’s installed getTrustedOrigins implementation confirms implicit base-URL trust, motivating the documented policy correction. No paid review/model service was enabled.
