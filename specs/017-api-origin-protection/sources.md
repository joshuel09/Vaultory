# Evidence and scope

Source audit2026-12-30 at3895f3c:
- backend/internal/transport/httpapi/server.go: six authenticated write registrations, no origin guard.
- backend/internal/transport/httpapi/errors.go and backend/api/openapi.yaml: existing envelope/401/404; global no403 wording must be narrowed when144 adds CSRF refusal.
- frontend/lib/api-proxy.ts and app/api/[...path]/route.ts: current streaming transport, auth exclusion, ordinary header copying/hop stripping; no runtime compatibility measurement performed here.
- frontend/lib/auth.ts, compose.yaml, compose.prod.yaml: existing auth trusted-origin configuration; Go has no matching config input yet.

Official guidance links and selected local policy are separated in policy.md. No production environment values were read or copied.143 changes only specification documents and the local ignored feature pointer. It does not implement protection or prove a live deployment safe.

Spec Kit: specify and clarify completed for017. Safe-method scope and ignored unknown metadata are explicit clarifications derived from the mutation-focused parent and referenced guidance. Next144 must generate plan/tasks/analyze for017 before implementation;145 executes this matrix. Feature016 is complete and must not receive this unrelated scope.
