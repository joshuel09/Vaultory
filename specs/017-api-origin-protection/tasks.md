# Tasks: API origin protection

## Setup/design
- [x] T001 Plan/research/data-model/contracts/quickstart for017; selected policy143 (production origin composition corrected during144 review) (FR-001–008).
## Contract first
- [x] T002 Add six403/source-header contract entries in backend/api/openapi.yaml and regenerate frontend/lib/types/api.ts (FR-004,005,008).
## Implementation144
- [x] T003 Add failing parser/set/config tests and implement backend/internal/origin/, backend/internal/config/config.go (FR-002,003,006).
- [x] T004 Add failing signal/route refusal tests and implement backend/internal/transport/httpapi/ origin guard/error/constructor (FR-001–005,007).
- [x] T005 Wire backend/cmd/vaultory-api/main.go; align Compose anchors, examples/README and intentional contract-client headers; keep raw refusal clients explicit (FR-005–007).
- [x] T006 Run backend/isolated DB, generated-contract, Compose and frontend quality checks; record bounded evidence in quickstart.md (SC-001–004 within144 scope).
## Runtime verification145
- [x] T007 Execute complete direct/built-proxy matrix and database/file no-mutation snapshots in backend/tests/contract/ and frontend/tests/e2e/ (FR-008; SC-001–004).
- [x] T008 Reconcile runtime evidence, source docs and parent102 closure only after145; current144 does not complete102.

Dependencies:T001→T002→T003/T004→T005→T006→T007/T008. Implementation144 completed T002–T006;145 runtime evidence is in runtime-verification.md. Parser and route reviews can be independent; database suites are serialized with-p1. No new feature/duplicate issues;144/145 already track slices.
