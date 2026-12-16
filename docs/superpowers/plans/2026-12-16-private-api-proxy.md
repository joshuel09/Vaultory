# Private API proxy failure boundary — issue #186

The installed Next.js rewrite proxy logs its complete target URL and raw Error on
upstream failure. The incoming-request logging switch does not cover this path.
The authorized #117/#186 scope requires private request text to stay out of logs.

Use an App Router catch-all handler for the existing non-auth `/api/*` transport.
Do not modify installed dependencies or globally replace console methods. Auth
continues through its existing more-specific route; Go remains authoritative.

Requirements and checks:

- Stream request and response bodies; preserve cookies, query text, HTTP methods,
  normal upstream statuses, response headers and early refusals. Strip hop-by-hop
  headers, including Connection-nominated headers. Do not follow upstream redirects.
- Use only the configured backend origin, never a host supplied by the request.
  Resolve it at runtime, as server-rendered Go calls already do. Keep the 60-second
  inactivity timeout and propagate client cancellation. No new dependencies or API types.
- On connection/header failure return a generic gateway error using the generated
  ErrorResponse shape and emit a fixed error event, without URL or Error content.
  Sanitize upstream body-stream errors before propagating them to Next.js.
- Regression tests use a real loopback HTTP upstream for query/cookie/status,
  headers, binary/compressed responses, >10 MiB bodies, early refusal, redirects,
  cancellation and failure canaries. Reproduce the installed rewrite logger leak
  independently before replacing the route wiring.
- Remove rewrite-only configuration and update affected deployment explanations.
  Run frontend gates, then the isolated real-stack auth/reset/upload canary and
  an actual Next.js proxy-outage check. Required CI must pass on the reviewed head.

This fixes the proxy boundary only. Module initialization, arbitrary background
or process output, global dependency logger paths and retention policy remain
separate #117/#186 work. Full browser CI is especially relevant to this change.
