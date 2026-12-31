# Runtime verification145

Scope: T007/T008 in feature017. Existing issue145 tracks this work; parent102 remains open until the runtime evidence is complete.

Plan: extend the isolated contract harness with exact row/file snapshots and valid mutation fixtures. Exercise P01–P23 variants on all six writes directly and through the production-built Next application proxy. Accepted sources must continue to authenticate; denied sources must preserve full rows and bytes. Test actual accepted writes through both layers as a snapshot positive control. Add browser checks for native same-origin requests and explicit missing/foreign sources; retain the full browser CI gate as compatibility evidence.

No application behavior, dependency or schema change is planned. Use a dedicated Compose project and throwaway database; never run the deleting contract harness against development data. Runtime results and matrix row mappings will be recorded after execution, not inferred from test names.

## Executed evidence — 2026-12-31

- `make test-origin-proxy` passed:43 source variants ×6 write operations ×2 layers =516 matrix cases, plus actual successful mutations and routing/session/ownership/conflict/retry probes. Both layers use the real Go transport/service/store, real PostgreSQL and image files; the proxy layer runs the production Docker image. Payloads are valid and each operation has a positive state-changing control.
- Each refusal compares all fields in collectibles, collectible_images, collectible_submissions, pending_image_deletions, audit_events and collectors, plus file paths and byte hashes. Prior fixture maintenance is drained, cases run serially, and no other actor uses this disposable database. These are fixture-scoped observations, not a guarantee about arbitrary deployments or concurrent actors.
- Complete isolated backend unit/internal/integration/contracts passed, including the direct matrix. Backend vet/build/tagged vet and frontend lint/typecheck passed.
- New native-browser test passed3/3 on desktop/tablet/mobile against a separate disposable application stack. Browser-generated Origin survives the app proxy; metadata is checked when emitted. Missing/foreign APIRequestContext sources return the exact generic403; rejected items do not appear in the gallery. Sign-up continues to use Better Auth.
- Existing full browser run52753034454 for merged212 passed. Application code is unchanged by145; the latest213 full browser CI result is tracked separately, without claiming it already passed.
- Five synthetic Compose cases (default/overridden dev port, production default/multiple/alias-only settings) pass primary-origin and Go/auth alignment assertions. Existing parser/config tests continue to pass. No deployment environment values inspected.
- Refusal diagnostics omit fixture origins, cookie value, body names, private IDs and file paths. Successful operations retain existing identifier-only operational logging;186/117 remain separate. Production Next logs omit the source canary.

## Matrix-to-evidence map

| Rows | Executed layer / evidence |
|---|---|
| P01–P23 and expanded invalid/repeated variants | runtimeSourceCases / TestOriginRuntimeMatrix; direct and production proxy, every write |
| P24–P26 | Runtime matrix safe methods, unsupported method/path and unknown-path refusal probes, both layers |
| C01–C03 | Config startup-validation and canonical parser tests from144; rerun in backend suite |
| C04–C05 | Five synthetic Compose configuration checks; primary origin retained for alias-only production settings |
| C06 | Every runtime request also carries forged forwarding host fields; they never rescue absent/foreign signals;144 unit test covers Referer/Host too |
| I01–I03 | Runtime no-session/expired/invalid-cookie probes; owner/foreign/expired/invalid/missing sessions with existing/absent resources on every write; accepted foreign/missing resource404, generic source403, exact snapshots;144 counting body/resolver tests remain green |
| I04 | Actual write controls, edit success/stale409/negative money400 and same-key replay identity; direct and built proxy |
| I05–I06 | Authenticated multipart write succeeds in both layers; missing/foreign/invalid source cases refuse without synthesized trust |
| I07 | Native browser sign-up via Better Auth; existing proxy auth-routing tests and full212 browser baseline |
| I08 | Exact envelope/no-store/all Vary fields/security header assertions; per-request refusal log canaries; existing standalone privacy tests in frontend CI |
| I09 | Full212 browser baseline plus new desktop/tablet/mobile native source/refusal journeys; no application behavior changed in145 |

## Reproduction and discoveries

`make test` covers direct behavior. `make test-origin-proxy` adds the production Next image and runs both layers with the same fixtures. Native journeys are `npx playwright test tests/e2e/origin-protection.spec.ts` against a running isolated stack.

Next can send more than one Vary header field. Header.Get reads only the first in Go; variance assertions must combine Header.Values rather than reporting a false transport defect. The test also waits for a generic403 through the proxy before starting comparisons, avoiding a cold-server race. Normal domain logs are outside the source-refusal diagnostic assertion.

Review213 corrections: the browser payload satisfies the generated AddCollectibleRequest type. Proxy CI runs in a separate visible, nonrequired job, preserving the three required checks. Each Make invocation selects a unique PID/time project name reused for start/run/cleanup; a real-recipe, stub-Compose concurrent regression test failed on the fixed name and passes after the correction.
