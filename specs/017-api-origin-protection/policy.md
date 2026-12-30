# API origin policy — issue143

Status: policy selected in143 (source baseline3895f3c), implemented in144 / PR212 after plan/tasks/analyze. The baseline observations below describe the pre-implementation state. Full runtime/browser matrix verification remains145; see quickstart.md for bounded implementation evidence.

## Confirmed baseline behavior before144

Go routes in server.go have no origin guard. Better Auth configures its own trustedOrigins. Non-auth browser API traffic now uses `app/api/[...path]/route.ts`/`lib/api-proxy.ts`, not the old rewrite named in102. That transport normally copies Origin and Sec-Fetch-Site, strips Host/hop-by-hop fields and writes X-Forwarded-Host; auth is excluded. Server-rendered Go reads carry cookies but normally no origin signal.

## Selected method/signal rule

Protect /api and /api/* for every method except GET, HEAD and OPTIONS. Those three remain side-effect-free and keep normal routing/auth behavior; this is the mutation-focused clarification of102’s non-GET shorthand. No new TRACE/CONNECT/unknown-method route is introduced: accepted signals merely reach existing routing.

1. Require a valid nonempty configured trust set before serving.
2. If Origin is present, require exactly one valid trusted origin. Present-empty, opaque null, invalid URLs and lists/repeated fields are refusals. Do not fall back from a present invalid Origin.
3. A single recognized same-origin fetch-site token is positive evidence. Recognized cross-site, same-site and none tokens veto protected requests, even with trusted Origin.
4. An unknown or otherwise unusable Sec-Fetch-Site value is ignored, not permission and not a veto: a valid Origin may still establish trust; absent Origin cannot. This includes empty/list/repeated/quoted/nonrecognized values. Header names are case-insensitive; token values are exact lowercase after HTTP outer space/tab trimming.
5. When Origin is absent, only one valid same-origin metadata value allows normal authentication to continue. Missing/unusable metadata, none, same-site or cross-site deny. No Referer, Host, Forwarded or X-Forwarded-* fallback.

Origin precedence therefore means invalid Origin cannot be rescued. Known contradictory metadata fails closed; unknown metadata does not disable otherwise valid Origin verification. The parent specifically chooses Origin-first; this is not presented as OWASP’s metadata-first algorithm.

## Origin identity and configuration contract

An accepted origin has an HTTP/HTTPS scheme, ASCII hostname or valid IP literal, and effective port. Normalize scheme/host case, IP address identity and omitted/default ports. Do not resolve DNS or apply suffix/substring matching. Reject missing host, userinfo, path (including trailing slash), query, fragment, wildcard, opaque/null, invalid/empty/out-of-range port and IP zone identifiers. Outer HTTP space/tab may be removed from a request field; embedded whitespace or non-ASCII origin serialization is invalid. A trailing-dot hostname is a separate explicitly configured name, never silently stripped. No implicit trust for localhost, sibling subdomains or the Go internal address.

The selected Go configuration name is `VAULTORY_TRUSTED_ORIGINS`: a comma-separated list of origins, with outer entry space/tab removed, no empty entries, canonical duplicates collapsed and no wildcard. Go startup must reject absent/empty/invalid lists with a static diagnostic that omits values. This variable was absent at the policy baseline;144 introduces it.

Use the same effective canonical set as Better Auth’s `BETTER_AUTH_TRUSTED_ORIGINS`. Development Compose must derive both from the existing localhost/loopback/frontend aliases and frontend-port setting. Production-shaped Compose feeds both from `${VAULTORY_PUBLIC_URL},${BETTER_AUTH_TRUSTED_ORIGINS:-${VAULTORY_PUBLIC_URL}}`: always include the primary public origin, then additional configured origins (or a harmless duplicate primary). Review144 verified Better Auth adds its base URL implicitly; replacing the primary with an alias-only list would make Go’s effective trust set narrower. This corrects the original143 replacement expression while retaining fail-closed parsing. Direct deployments must provide the same set to both services. Existing wildcard/path-bearing auth settings must be corrected, not silently accepted/narrowed by Go. Configuration agreement is tested, not assumed from naming.

These are public frontend origins, not backend:8080, request Host or client-asserted forwarded host/protocol. TLS termination must configure the public HTTPS identity explicitly. No deployment values were inspected. Better Auth retains its independent origin check; Go’s cookie/session verification remains mandatory.

## Refusal, privacy and transport contract

Before application body decoding, session resolution or resource lookup, reject protected requests lacking acceptable evidence. Generic403 uses the existing Go envelope: error.code=`invalid_origin`; error.message=`This request could not be verified. Refresh the page and try again.` No fields or echoed request/config values. Add this response to all six write operations in OpenAPI and regenerate frontend types in144.

A CSRF403 is resource-independent: the same refusal occurs for missing/invalid cookies and existing/nonexistent/other-collector IDs. It never confirms resource existence. After source acceptance, current401 and private-resource404 rules remain unchanged. Update the old errors.go/OpenAPI wording that says there is no403 anywhere so it specifically describes ownership denials.

No collector row/version, image bytes/row, deletion queue, submission metadata or audit event may change on a refused operation. Ordinary safe operational request logging remains; do not log Origin, metadata, cookies, request bodies, private URLs or configuration values. Keep existing response security headers. Refusals get Cache-Control:no-store; protected responses merge Vary:Origin,Sec-Fetch-Site without removing other entries. Do not introduce CORS allow permissions.

Normal proxy requests preserve the browser’s signals; never synthesize trusted Origin/same-origin metadata to make missing-header clients pass. Keep existing hop-by-hop/Connection-nominated stripping, cookie/body streaming, cancellation, multipart capacity and private-free diagnostics. A signal lost in transit is unavailable, not an excuse to trust X-Forwarded-Host. Nonbrowser clients can assert these headers; this layer is CSRF defense, not authentication. Legacy write clients need an explicit trusted Origin. Safe reads remain compatible.

## Delivery handoff

144: configuration validation and composition/examples; guard wiring; generic refusal/OpenAPI/generated types; direct unit/contract adaptation; privacy-safe logging.145: all matrix rows, database/file no-mutation checks and built-proxy/browser journeys. Tests/helpers that currently write directly to Go without headers need intentional trusted-origin fixtures. Do not weaken the missing-header rule to make them pass. No application code is changed by143.

## External references checked2026-12-30

[OWASP CSRF prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html) distinguishes safe reads, untrusted sibling sites and missing-source risk. Vaultory selects its own stricter write policy above; it adds no cookie/token mechanism here.

[MDN Origin](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Origin) describes the scheme/host/port signal and opaque null cases. [Fetch Metadata Working Draft](https://www.w3.org/TR/2026/WD-fetch-metadata-20260921/) defines site relationships and recommends ignoring invalid values; its draft status is retained. Unknown metadata is therefore unavailable rather than a new trust grant. These sources are guidance, not runtime proof for this repository.
