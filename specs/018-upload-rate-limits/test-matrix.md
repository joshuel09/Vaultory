# Upload admission verification matrix — expectations only

Status146: none of these new quota cases have been executed.147/148 must record actual observations before parent103 is complete. Freeze authoritative decision time for deterministic races/boundaries; do not rely on sleeps or client clocks. Initial N=20, W=900s.

| ID | Scenario | Required observation |
|---|---|---|
| A01 | First qualifying upload, empty allowance | One committed admission before multipart read/decode; ordinary success remains possible |
| A02 |19 active admissions, then two sequential requests | First admits place20; second429 with no additional reservation |
| A03 |100 simultaneous requests at fixed time, empty account | Exactly20 admissions/80 quota refusals; zero lost first-use increments |
| A04 | Same100-request race split across two instances | Same collective20/80 result, not20 per instance |
| A05 | Another collector runs its own100 requests | Its20 admissions are independent; no cross-account debit |
| A06 | Restart/change serving instance after20 admissions | Still limited before expiry; durable state preserved |
| A07 |20 admissions at t0; test immediately before t0+900s, then exactly at boundary |429 before, allowance at exact boundary; no calendar reset |
| A08 | Admissions staggered one second apart | One place returns as each individual admission expires; newest remain counted |
| A09 | Requests contain forged collector/clock/IP/forwarded fields | Verified collector/shared decision time remain authoritative |
| A10 | Client/instance clocks differ | Same authority yields consistent interval and retry decision |
| F01 | Local file courtesy check prevents network request | No server admission |
| F02 | Invalid/missing session with accepted source | Existing401; no admission or content processing |
| F03 | Refused source with any session | Existing generic403 before identity/admission; no admission |
| F04 | Missing file/malformed multipart after admission | Existing415; one admission retained |
| F05 | Oversized envelope/file after admission | Existing413; one admission retained |
| F06 | Unsupported or malformed image after admission | Existing400/internal image failure as applicable; one admission retained |
| F07 | File/storage/database image-write failure after admission | Existing safe failure/cleanup behavior; admission retained |
| F08 | Cancellation/crash after admission commit, before body processing/success | One admission remains after restart; no refund |
| F09 | Confirmed admission transaction rollback before commit | No admission; no content processing |
| F10 | Admission commit acknowledgement lost/uncertain | Fail closed, no content processing; actual durable zero/one result remains authoritative; no guessed refund/double reservation |
| F11 | Exhausted allowance with malformed/large/valid body, each |429 wins without examining contents; no new admission/image/audit/file mutation |
| F12 | Admission state unavailable before a commit |503 safe file-field error, no invented retry delay, no decoding/image writes |
| C01 |429 error | Exact stable code/message/file-field envelope, no-store, integer Retry-After and retained security/source variance headers |
| C02 | Retry time with subsecond remainder | Positive ceiling to seconds, based on same decision/oldest active expiry |
| C03 | Place is already available at decision instant | No429, no negative/zero denial delay used as substitute for admission |
| C04 |503/429 privacy | No raw account/file/body/cookie/address/query/config/storage detail; generic errors independent of other collectors |
| C05 | Direct Go and production-built application proxy | Same outcomes/headers/body/cookies; proxy invents no source/admission permission |
| C06 | API seam | OpenAPI version/429/503/header definitions updated in147; generated frontend types agree |
| R01 | New-photo quota refusal on desktop/tablet/mobile | Accessible file explanation; entered collectible values preserved; valid save without new photo still works |
| R02 | Replacement-photo refusal | Current linked photograph remains; no accidental unlink or edit/version change |
| R03 | Manual retry after genuine expiry with no intervening account activity | Admission and upload succeed; no reload/restart needed |
| R04 | Another session of same account uses a returning place first | Server reevaluates; UI countdown never grants admission or auto-retries |
| R05 | Two independent collectors in browsers | One collector's exhaustion/retry hint never blocks or reveals the other's allowance |
| R06 | Existing reads/edits/add/delete/restore/rendition/auth flows | Not charged as uploads; source/session/private ownership/versions/money/submission behavior intact |
| M01 | Persistence migrations up/down/up | Reversible in isolated database; no collector/image/collection data lost |
| M02 | Expired metadata maintenance | Bounded work, including inactive collectors; active-window admissions never removed; no raw request data retained |

## Evidence discipline

For429 and pre-admission503, compare actual stored row fields/versions, pending-file-deletion queues, collection audits, image paths and bytes, not counts alone. Separately compare admission metadata:429/confirmed rollback add none; committed admitted failures retain exactly one. Uncertain commit cases must observe the actual durable result and never assert a guaranteed rollback without evidence.

Instrument content-reading/decoding/storage to prove refused requests cannot reach them. Use successful uploads and valid payloads as positive controls. Drain fixture maintenance and serialize isolated database cases; race tests must use independent callers/instances and a barrier. Source/header/cache/log behavior must be checked through the built transport as well as directly. Do not print raw fixture headers or private contents in failures. No broad log-privacy or deployment-capacity claim follows from this matrix.
