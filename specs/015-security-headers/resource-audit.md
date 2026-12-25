# CSP resource audit — issue139

Scope: verify feature015’s existing nonce decision against landing, authentication and collection flows in development and production builds. This audit does not propose a new policy.

## Verification plan

- Use a disposable Compose project and database, leaving the developer stack untouched.
- Run the existing security-header browser journeys against development and production frontends.
- Measure script, style, image and connection resource schemes/origins and policy violations without recording fixture accounts or private content.
- Record current source revision, commands, outcomes and remaining limits here before claiming completion.

## Results

Development Chromium: 3/3 existing security tests passed with no retries (17.2s), using a 120-second per-test budget. The initial cold run hit the default 30-second limit during navigation; it was not counted as successful verification.

Normal-page trace: 12 document requests with 12 distinct nonces, 63 script requests, 13 stylesheet requests, 7 image requests, 7 fetch requests, and 12 HMR WebSocket connections. All network requests were same-origin; no external, blob/data image or font requests were observed. The captured HTML contained 295 inline and 70 external nonced script elements and 13 inline style attributes. Zero unexpected CSP console events; the browser test also asserts zero policy violations. Production measurement remains pending.

Counts describe this observed journey, including repeated requests/elements, rather than unique assets or exhaustive application coverage.
