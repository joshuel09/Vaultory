# Tasks: durable upload limits

## Setup/foundation
- [x] T001 Generate plan/research/data-model/contracts/quickstart in specs/018-upload-rate-limits/ and analyze coverage (FR-001–010).
- [ ] T002 Add contract0.7.0 responses in backend/api/openapi.yaml and regenerate frontend/lib/types/api.ts (FR-007,008).
## US1 — account isolation and atomicity147
- [ ] T003 [US1] Add failing real-database tests in backend/internal/store/postgres/upload_admissions_test.go and migration015/store implementation (FR-001–004; SC-001,002).
- [ ] T004 [US1] Implement service admission and pre-multipart wiring in backend/internal/collection/upload_admission.go and transport/httpapi/images.go (FR-002,004,006).
## US3 — failure accounting147
- [ ] T005 [US3] Add failure/pre-body/503 contract tests in backend/tests/contract/upload_admission_test.go and render safe errors in transport/httpapi/errors.go (FR-005–008; SC-003).
- [ ] T006 [US3] Add bounded expiry cleanup in store/service/startup and tests in upload_admissions_test.go (FR-010).
## Backend verification147
- [ ] T007 Run backend/full isolated storage/integration/contracts, migrations and frontend gates; update specs/018-upload-rate-limits/quickstart.md and pending docs/deferred.md status (FR-001–008,010).
## US2 — recovery148 (future)
- [ ] T008 [US2] Extend generated-client header/error handling and preserve current photo in frontend/lib/api/errors.ts and components/collection/ImagePicker.tsx (FR-007,009).
- [ ] T009 [US2] Prove independent-collector recovery/expiry and existing photo/form retention in frontend/tests/e2e/ and complete test-matrix.md evidence before103 closes (FR-008–010; SC-004).

Dependencies:T001→T002→T003→T004/T005→T006→T007;148 T008→T009 after backend. No parallel agents required. Storage/contract verification is serialized; test data never targets the app database.147 covers T002–T007; T008/T009 remain148. Independent acceptance: US1 real atomic admission race/state; US3 invalid/unavailable/pre-body controls; US2 browser recovery. Files in separate layers can be reviewed independently, but contract precedes callers.
