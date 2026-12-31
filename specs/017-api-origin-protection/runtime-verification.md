# Runtime verification145

Scope: T007/T008 in feature017. Existing issue145 tracks this work; parent102 remains open until the runtime evidence is complete.

Plan: extend the isolated contract harness with exact row/file snapshots and valid mutation fixtures. Exercise P01–P23 variants on all six writes directly and through the production-built Next application proxy. Accepted sources must continue to authenticate; denied sources must preserve full rows and bytes. Test actual accepted writes through both layers as a snapshot positive control. Add browser checks for native same-origin requests and explicit missing/foreign sources; retain the full browser CI gate as compatibility evidence.

No application behavior, dependency or schema change is planned. Use a dedicated Compose project and throwaway database; never run the deleting contract harness against development data. Runtime results and matrix row mappings will be recorded after execution, not inferred from test names.
