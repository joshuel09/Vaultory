# Verification guide

Use isolated Compose test project only. `docker compose --env-file /dev/null -p vaultory-upload147 --profile test run --rm --build backend-test` runs unit/internal and serial tagged storage/integration/contracts; do not point deleting harnesses at development data. Package-local tests use a private fixed-time helper for exact boundaries; production uses database clock after locking.

Verify100 simultaneous admissions across two stores produce20/80, another collector gets20, reconstructed stores retain state, exact/staggered expiry and positive retry ceiling. Test cancellation under held collector lock, closed pool503, committed invalid-image attempts and no new admission/body read on429. Compare actual image state on refusals. Expired cleanup removes at most100, preserves active rows and existing data; test isolated migrations up/down/up.

Generate API types, backend vet/build/unit/tagged vet, frontend lint/typecheck/unit/build/standalone. Record executed results here after work; planned36-case matrix is not automatically complete.148 retains accessible picker/image preservation, retry header propagation, independent-browser recovery and remaining runtime matrix. No feature-complete103 claim from147 alone.
