# Origin protection verification matrix

These are the selected expectations for144/145. Executed observations and per-layer limits are in [runtime-verification.md](runtime-verification.md). Use synthetic origins A=`https://app.example`, B=`https://other.example`. A is configured; explicit default port443 is equivalent. Requests must reach the application: illegal HTTP framing/control bytes may be rejected by net/http before this policy and are not promised403.

PASS means source check permits normal routing/session/ownership/validation, not unconditional success. DENY means generic invalid_origin403 and no application mutation. Apply P01–P23 to every current write below, directly and through the built application proxy where meaningful; test duplicate wire fields directly because transports can coalesce them into lists.

## Source/method cases

| ID | Origin | Sec-Fetch-Site | Expected |
|---|---|---|---|
| P01 | A | same-origin | PASS |
| P02 | A | absent | PASS |
| P03 | absent | same-origin | PASS |
| P04 | absent | absent | DENY |
| P05 | B | same-origin | DENY; no rescue |
| P06 | B | absent | DENY |
| P07 | null | same-origin | DENY |
| P08 | present-empty or only outer space/tab | same-origin | DENY |
| P09 | invalid URL/relative value | same-origin | DENY |
| P10 | repeated Origin, even identical | same-origin | DENY |
| P11 | comma/space-separated origin list | same-origin | DENY |
| P12 | A | cross-site | DENY; contradiction |
| P13 | A | same-site | DENY; contradiction |
| P14 | A | none | DENY; unsafe navigation not exempt |
| P15 | absent | cross-site/same-site/none, each | DENY |
| P16 | absent | unknown/empty/quoted/list/repeated value, each | DENY; no usable evidence |
| P17 | A | unknown future token | PASS via Origin; metadata ignored |
| P18 | A | empty/quoted/list/repeated value, each | PASS via Origin; metadata ignored |
| P19 | A | SAME-ORIGIN | PASS via Origin; unknown value ignored |
| P20 | absent | SAME-ORIGIN | DENY; exact value required |
| P21 | A with HTTP outer space/tab | same-origin with outer space/tab | PASS |
| P22 | lookalike suffix, wrong scheme/port, userinfo/path/query/fragment/non-ASCII serialization, each | same-origin | DENY |
| P23 | equivalent host/scheme case or default port | same-origin | PASS after canonicalization |
| P24 | any/absent | any/absent | GET/HEAD/OPTIONS bypass this write guard; existing routing/auth applies |
| P25 | A | same-origin | unsupported protected method/path reaches existing404/405; no new handler |
| P26 | B/absent | absent | protected unknown /api path receives same generic403; no resource oracle |

Additional origin-parser cases: canonical configured IPv4/IPv6 accepted; invalid IP/zone/port rejected; trailing-dot alias differs unless explicitly configured; whitespace inside an origin rejected. Never substring/suffix-match an allowlisted host.

## Complete write inventory (server.go baseline3895f3c)

| Write | No-mutation assertions on DENY |
|---|---|
| POST /api/collectibles | no collectible, submission or creation audit added |
| PUT /api/collectibles/{collectibleId} | fields/version/image link and audit unchanged |
| DELETE /api/collectibles/{collectibleId} | no Trash transition/version or audit change |
| POST /api/trash/{collectibleId}/restore | no restore/version or audit change |
| DELETE /api/trash/{collectibleId} | parent/image/deletion queue/files/audit unchanged |
| POST /api/images | no image row or stored original/rendition bytes |

Compare actual record fields/versions, queue and file state, not counts alone. Drain prior fixture maintenance before baseline; no unrelated actor runs during refusal assertions. Instrument that rejected calls never reach body-decoding, resolver or application handlers. Do not print fixture content or raw headers in failure diagnostics.

## Configuration and integration gates

| ID | Case | Expected |
|---|---|---|
| C01 | absent/empty/empty-entry list | safe startup failure, no wildcard fallback |
| C02 | valid canonical list / equivalent duplicates | valid normalized set / duplicates collapsed |
| C03 | wildcard, null, userinfo, non-HTTP(S), path/trailing slash, query/fragment, invalid host/port, each | safe startup failure without values |
| C04 | development frontend-port override | Go and Better Auth effective sets agree |
| C05 | production-shaped public URL default, explicit multiple-origin override and alias-only override | effective sets agree; no internal host inference |
| C06 | forged Host/Forwarded/X-Forwarded-* with untrusted Origin | DENY; never an alternate trust source |
| I01 | PASS but no/expired session | existing401, no collector content |
| I02 | PASS, valid session, absent/other-collector resource | identical404; no ownership403 |
| I03 | DENY with any session/resource combination | identical generic403, no lookup/mutation |
| I04 | accepted versioned edit, stale version, invalid money and live retry | existing success/409/validation/idempotency behavior |
| I05 | built proxy with valid browser Origin/metadata, cookies and multipart upload | original signals/body/cookies forwarded; existing success/size behavior |
| I06 | built proxy with absent or foreign signals | absence not fabricated; Go policy decides/refuses |
| I07 | auth paths | Better Auth owns routing/checks; never forwarded to Go |
| I08 | refusal response/log output | envelope/code/no-store/Vary/security headers; no raw origin/cookie/body/config/private path |
| I09 | normal landing/auth/gallery/Trash/edit/add/photo flows in real browsers | no functional regression; same-origin writes succeed |

143 recorded expectations only.145 records actual per-layer observations and limits in runtime-verification.md; refer to that evidence before treating a row as executed.
