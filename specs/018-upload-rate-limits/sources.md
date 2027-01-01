# Source evidence and implementation handoff —146

Inspected2027-01-01 at merged main50da3ac, plus GitHub103/146/147/148 and previous213 review/browser outcome. These are repository facts; the selected20/900s default and new429/503 behavior are future design choices.

## Verified facts

- `backend/internal/transport/httpapi/server.go` / `origin.go`: unsafe API sources are checked before session resolution; upload is a Go-owned POST route.213 full browser run52950214418 completed successfully; its three review threads are resolved.
- `backend/internal/transport/httpapi/images.go`: MaxBytesReader and FormFile currently run before service.UploadImage. Current errors include415 multipart,413 size,400 unsupported format and500 internal error, with existing file-field envelopes where defined. No durable quota call exists here.
- `backend/internal/collection/upload_image.go`: decoding is the first upload-service operation. It derives/stores original and rendition, inserts the image row, then starts coalesced abandoned-upload maintenance after success. Reservation only at image-row insertion or after FormFile would miss expensive invalid attempts.
- `backend/internal/imaging/` and live OpenAPI: existing10MiB file limit plus1MiB multipart slack in the handler; formats JPEG/PNG/WebP.146 does not change those limits.
- `backend/api/openapi.yaml`0.6.0: POST /images has no429/503 quota responses. Existing “a refused upload stores nothing” describes the image behavior and needs narrowing when durable admitted attempts are introduced.
- `frontend/lib/api/images.ts`: posts FormData; obvious size/type checks may stop a request locally. `frontend/lib/api/errors.ts`: ApiError carries status/code/message/fields/current, but toApiError does not retain Retry-After.
- `frontend/components/collection/ImagePicker.tsx`: upload-error catch sets a message and calls onChange(null). Thus retaining a current replacement image on quota/unavailability failure requires a deliberate148 change/test. This source behavior is verified; no claim is made that a server-side image has already been deleted by the error itself.
- `docs/deferred.md`: upload-rate limiting remains deferred before public exposure. Specifying a limit is not enforcement and must not remove its pending status.
- Existing maintenance uses bounded/coalesced work and final background registration/drain. New metadata cleanup must respect that lifecycle instead of creating detached jobs after shutdown.

## Delivery boundaries

146: this spec/policy/matrix/checklist and source map; no application, database, live contract or generated-type change.147: run plan/tasks/analyze for018, then contract-first implementation, reversible persistence, atomic first-use/multi-instance admission before content processing, safe errors and bounded metadata maintenance.148: generated-client/error-header wiring, accessible picker feedback retaining existing image/form, isolated recovery/separation tests and real-browser evidence.

147 must choose an atomic storage/clock/retention design, not simply add an instance-local map. Verify the first-use race, committed failures, rollback/uncertain outcome, expiry and restart before declaring durability. There is no new quota implementation in146. Keep parent103 open and the deferred row pending until147 and148 are verified.

The initial numeric policy is unmeasured, not a capacity benchmark. No production configuration, secrets, traffic or collector data was inspected. Broader log-privacy work186/117 and the held contributing-link draft125 are outside this feature slice.
