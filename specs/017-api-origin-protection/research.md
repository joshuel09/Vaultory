# Research/decisions

- Reuse selected policy.md exactly; no new stakeholder ambiguity. Unknown metadata is unavailable, not a grant; invalid present Origin cannot fall back.
- Share one standard-library canonical parser between config/request consumers in internal/origin; return only fixed invalid-input diagnostics, never net/url errors quoting input.
- Validate both process config and server construction; zero-value sets fail closed even for metadata fallback.
- Compare scheme/ASCII host/effective port; use netip for IP normalization, reject zones and malformed numeric addresses; no DNS or wildcard rules.
- Gate before authentication/resource lookup;403 is uniform source refusal, not an ownership result. Preserve existing error-envelope and response security middleware.
- Use one Compose origin anchor for each service pair to prevent textual drift. No proxy header synthesis or cookie change.
- No database migration. Tests use existing isolated databases. Full direct/proxy/browser state snapshots remain145, not claimed by unit or baseline CI.

Sources: existing policy.md/sources.md; Go config/server/proxy code and Compose baseline920d40a. No production environment values inspected.
