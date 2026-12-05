# Quickstart & Validation: Docker Development Environment

**Feature**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md) | **Date**: 2026-09-14

How to run and validate this feature once it is built. Every walkthrough maps to numbered acceptance
scenarios in `spec.md`, so a reviewer can work down the list and see each requirement hold.

This is the developer-facing interface for feature 002 — the commands themselves. There is no
`contracts/` directory for this feature and no new data model; see the plan's Project Structure for
why.

---

## Prerequisites

- Docker Engine with **Compose v2.22 or newer** — `docker compose watch` requires it
  (research Decision 2). Check with `docker compose version`.
- Nothing else. No Go, no Node, no PostgreSQL, no `golang-migrate`. That is the point (FR-003).

```bash
cp .env.example .env      # ports and development-only values; edit only if something collides
```

---

## Walkthrough A — Start the stack from a clean clone

Covers User Story 1 scenario 1, FR-001, FR-002, FR-003, FR-004.

```bash
make up          # or: docker compose --profile dev up --build
```

Expect, in order: PostgreSQL starts and passes its health check; the `migrate` service applies all
migrations and exits successfully; the backend starts only after that; the frontend starts.

Then open <http://localhost:3000> and create an account. Feature 004 removed the seeded
development collectors and the sign-in that minted sessions for them; registration is the only way
into a vault now.

```bash
curl -s -c /tmp/vaultory.jar -X POST http://localhost:3000/api/auth/sign-up/email \
  -H 'Content-Type: application/json' -H 'Origin: http://localhost:3000' \
  -d '{"email":"you@example.test","password":"a-long-enough-password","name":"you"}'
```

**The core proof**: no toolchain was installed on the host, and Vaultory is running.

To confirm migrations really did run before the backend served anything, check the ordering in the
logs — the backend's "listening" line must come after the migration service exits.

## Walkthrough B — Add a collectible, exactly as on the host

Covers User Story 1 scenario 2.

Through the browser, add a collectible with a photograph and confirm it appears in the gallery with
its image. Then confirm the same through the API:

```bash
curl -s -b /tmp/vaultory.jar -X POST http://localhost:3000/api/collectibles \
  -H 'Content-Type: application/json' \
  -d '{"submissionKey":"'"$(uuidgen)"'","name":"Docker Sentinel","collectionStatus":"owned"}' | jq
```

Expect `201`. Everything in feature 001's
[quickstart](../001-add-browse-collectibles/quickstart.md) — Walkthroughs A through I — must behave
identically here. That is the real acceptance test for this feature: **nothing about Vaultory
changes, only where it runs.**

## Walkthrough C — Data survives a restart

Covers User Story 1 scenario 3, FR-006, SC-005.

```bash
make down        # stops and removes containers; volumes are kept
make up
```

Expect every collectible from Walkthrough B still present, with its image still loading. Losing
uploaded images here would leave image rows pointing at bytes that no longer exist — worse than
losing both (research Decision 6).

## Walkthrough D — A source change without a rebuild

Covers User Story 1 scenario 4, FR-010, SC-004.

```bash
make watch       # or: docker compose --profile dev watch
```

With that running, edit a heading in `frontend/app/collection/page.tsx` and save. Expect the browser
to reflect it within about ten seconds, with no image rebuild.

Then edit a log line in `backend/cmd/vaultory-api/main.go` and save. Expect the backend to restart
and the change to appear in the logs.

Finally, edit `backend/go.mod` or `frontend/package.json`. Expect a rebuild this time — dependency
manifests are the case where a rebuild is correct.

## Walkthrough E — Run the suites that have never run

Covers User Story 2, FR-013, FR-015, FR-016, SC-003, SC-008. **This is the walkthrough that closes
the gap left by feature 001.**

First, record the state of the development database so the claim in SC-008 is checked rather than
assumed:

```bash
BEFORE=$(docker compose exec -T postgres psql -U vaultory -d vaultory_dev -tAc \
  'SELECT count(*) FROM collectibles')

make test        # or: docker compose --profile test run --rm backend-test

AFTER=$(docker compose exec -T postgres psql -U vaultory -d vaultory_dev -tAc \
  'SELECT count(*) FROM collectibles')
[ "$BEFORE" = "$AFTER" ] && echo "PASS: development data untouched" || echo "FAIL: tests touched development data"
```

Expect the backend unit, integration, and contract suites to run against the throwaway test database
and report results — and the development database to be unchanged.

Confirm the exit code is usable in automation (FR-016):

```bash
make test; echo "exit: $?"
```

## Walkthrough F — The browser suite

Covers User Story 2 scenario 2, FR-014.

```bash
make up          # the e2e suite runs against a running stack
make test-e2e    # or: docker compose --profile e2e run --rm e2e
```

Expect Playwright to run feature 001's 138 tests across three viewports and report results.

## Walkthrough G — Production images

Covers User Story 3, FR-017, FR-018, FR-019, FR-020, SC-006.

```bash
make prod-build
```

`make prod-build` rather than a bare `docker compose build`: `compose.prod.yaml` marks
`POSTGRES_PASSWORD` and `VAULTORY_SESSION_SECRET` required with `${VAR:?}`, and Compose
interpolates the whole file even for a build, so a bare build fails on variables the build does not
use. The target supplies throwaway values; `up` still demands real ones.

The images are named for the Compose project, which is `vaultory-prod`:

SC-006 is measured with one command: the flattened filesystem a container of the image runs on,
as `docker export` streams it. Not `docker image ls` or `docker image inspect`: on Docker's
containerd image store those also count a compressed copy of every layer, which is how the first
measurement below read 458.6 MB. Not the sum of `docker history` either, which reads a few MB
higher. For the same frontend image the three gave 191.1, 198.4 and 259.5 MB, and only the first is
SC-006's number:

```bash
for i in vaultory-prod-backend vaultory-prod-frontend; do
  c=$(docker create "$i")
  docker export "$c" | wc -c | awk -v i="$i" '{printf "%s: %.1f MB\n", i, $1/1e6}'
  docker rm "$c" >/dev/null
done
docker version --format '{{.Server.Arch}}'   # record the architecture with the figures
```

Expected since #29 (SC-006 as amended: backend under 150 MB, frontend under 225 MB, on each
architecture):

| Image | arm64 | x86-64 |
|---|---|---|
| `vaultory-prod-backend` | 20.6 MB, measured 2026-10-25 | not yet measured |
| `vaultory-prod-frontend` | **191.1 MB**, measured 2026-10-25 by `make prod-build` and `docker export` in the review of #53; it boots as uid 65532 | **not yet measured** — record the first figure here; the amd64 Node binary need not be the same size |

The arm64 frontend figure confirms the projection in research.md (156.3 + 32.3 + 1.0 ≈ 190 MB),
down from 461 MB before #29.

**History** — measured on 2026-09-17, arm64, Docker 29.8.0, on the bookworm-slim runtime that #29
replaced:

| Image | Size | SC-006 (150 MB) |
|---|---|---|
| `vaultory-prod-backend` | **20.5 MB** | passes, with 7x of headroom |
| `vaultory-prod-frontend` | **458.6 MB** | **fails, by 308 MB** |

The frontend layer breakdown says why, and says that nothing in this feature could have fixed it:

| Layer | Size |
|---|---|
| Debian bookworm base | 108 MB |
| Node 22 runtime | 151 MB |
| npm and friends | 7.3 MB |
| `.next/standalone` | 85.3 MB |
| `.next/static` + `public/` | 1.0 MB |

The application's own contribution was ~86 MB; the runtime underneath it ~266 MB. #29 took both
options this paragraph used to name: a smaller base (distroless, 156 MB), and a revised criterion,
because no Node runtime fits in 150 MB. See research.md, Decision 5, revision of 2026-10-22.

An earlier estimate in this file put the figure near 270 MB. That was too low — it was built from
compressed registry layer sizes and on-disk `du` output, which are not what `docker image ls`
reports. The measurement above supersedes it.

Then confirm the images contain no toolchain and do not run as root:

```bash
docker run --rm --entrypoint sh vaultory-prod-backend -c 'echo reachable'
# Expect a failure: distroless has no shell at all (FR-017)

docker run --rm --entrypoint sh vaultory-prod-frontend -c 'echo reachable'
# Expect a failure: the frontend is distroless too since #29 — no shell, no npm (FR-017, SC-006)

docker image inspect --format '{{.Config.User}}' vaultory-prod-backend vaultory-prod-frontend
# Expect a non-root uid for both, 65532 for the frontend — never empty, never 0 (FR-018).
# Inspected rather than run: neither image has an `id` binary to run.
```

And the security check in FR-019 — **superseded by feature 004, and kept here only so the change
is legible.**

When this was written, the production image excluded a development resolver with a `production`
build tag, and the two refusals below were the check. Feature 004 deleted that resolver outright,
so there is nothing left to exclude and the tag went with it. Running these commands now will not
reproduce what they describe:

```bash
# HISTORICAL — this is no longer how it works.
docker run --rm -e VAULTORY_DEV_IDENTITY=enabled ... vaultory-prod-backend
# was: "development identity is not available in a production build"
```

The equivalent check today is in
[`specs/004-collector-authentication/quickstart.md`](../004-collector-authentication/quickstart.md)
walkthrough G: the service refuses to start without a session secret of usable length, and the
shipped binary is searched for any trace of the resolver, with a control string proving the search
itself works.

---

## Walkthrough H — Failure modes

Covers the spec's edge cases.

```bash
# Port conflict (FR-008, FR-009)
VAULTORY_DB_PORT=5432 make up     # with something already on 5432
# Expect a failure naming the port. Then resolve it without editing a tracked file:
echo 'VAULTORY_DB_PORT=5433' >> .env && make up

# Starting twice (FR-005)
make up && make up
# Expect no duplicated collectors, no error on already-applied migrations

# Deliberate data removal (FR-007) — destroys everything, on purpose
make reset        # or: docker compose --profile dev down -v
```

`make down` keeps data; `make reset` discards it. The difference must be obvious enough that nobody
runs the second by accident.

---

## Acceptance summary

| Requirement | Walkthrough |
|---|---|
| FR-001 to FR-004 — one command, migrated, seeded, no toolchain | A |
| FR-005 — starting twice is safe | H |
| FR-006, FR-007 — data persists; deliberate removal exists | C, H |
| FR-008, FR-009 — port conflicts named and overridable | H |
| FR-010, FR-011, FR-012 — live reload, caches, logs | D |
| FR-013 to FR-016 — suites runnable, isolated, exit codes | E, F |
| FR-017 to FR-020 — production images | G |
| FR-021, FR-022 — no committed secrets, configurable | A, G |
| Nothing about Vaultory changes | B |

## Troubleshooting

| Symptom | Likely cause |
|---------|--------------|
| `docker compose watch` is not a command | Compose is older than v2.22 (research Decision 2) |
| The backend starts before migrations finish | `depends_on` is missing `condition: service_completed_successfully` |
| A source change does nothing | The path is not covered by a `develop.watch` rule, or `make watch` is not running |
| Uploaded images vanish after a rebuild | The image store is on container storage rather than a named volume (research Decision 6) |
| A test run emptied the development collection | The test runner is pointed at the development database — the one thing Decision 4 exists to prevent |
| Frontend start is slow every time | `node_modules` is not on a persisted volume (research Decision 8) |
| The production backend image will not start | Expected until the FR-019 check in `main.go` is reconciled; see the plan's Complexity Tracking |

### Production review verification — 2026-11-18

On arm64, `make prod-build` completed and exported filesystems measured 13,742,592 bytes
for the backend and 191,536,640 bytes for the frontend (191.5 decimal MB), below SC-006.
The frontend runs as UID 65532; Sharp and TypeScript are absent from its runtime trace.
This refreshes the earlier arm64 figure; amd64 remains unmeasured. Production server-side
reads require `VAULTORY_BACKEND_ORIGIN=http://backend:8080` at runtime as well as build time
(fixed in PR #98). Browser verification uses a separate Compose project, captured mail,
and the development suite's test-only auth limits to accommodate shared-address test users.

Production browser run on 2026-11-18: **406 passed, 4 failed, 2 flaky, 8 skipped**
across desktop/tablet/mobile (7.3 minutes). The failures reported `page.goto` interrupted
by another navigation to the same gallery URL after writes; this is not a clean pass.
PR #53 remains open pending investigation and a passing production run.

**Final production browser verification (2026-11-21): 412 passed, 8 skipped, no
failures or retries, 8.5 minutes**, across desktop/tablet/mobile. Includes navigation
fixes from PRs #120 and #123. Production images used the isolated stack and test-only
auth limits described above. amd64 size and cross-architecture verification remain
unmeasured; this result establishes arm64 operation only.

### Multi-platform build verification (#108)

Build production Dockerfiles for both targets without publishing images:

```bash
docker buildx build --platform linux/amd64,linux/arm64 --output type=oci,dest=/tmp/vaultory-backend.oci backend
docker buildx build --platform linux/amd64,linux/arm64 --output type=oci,dest=/tmp/vaultory-frontend.oci frontend
```

Inspect each OCI archive's image index for both target manifests. These commands
verify builds, not native x86-64 runtime behavior or exported filesystem size;
issue #107 remains separate. Archive destinations are temporary local artifacts.

**Verified 2026-11-28:** both commands completed on Docker Desktop arm64,
BuildKit v0.33.0, source `9be8b75`. Both OCI archives contain Linux amd64 and
arm64 image manifests, and each image configuration agrees with its platform.
Backend manifest prefixes: amd64 `3c233d1f8070`, arm64 `1f687453a0f1`.
Frontend manifest prefixes: amd64 `afa4e2165a43`, arm64 `af889a99e253`.
No images were pushed. amd64 frontend build used emulation; no native x86-64
runtime or size claim is made. CI was not expanded: this verification performs
foreign-architecture dependency installation and a full Next.js build, so it is
not a cheap addition to every Dockerfile PR.

### Bounded development-page diagnosis (#129)

With a disposable migrated database and the frontend's restricted auth role configured:

```bash
python3 scripts/probe-dev-pages.py --url http://localhost:3000
```

This optional diagnostic uses Python's standard library, a60-second loop budget and
at most10-second request timeouts. It sends no credentials/cookies, reports response
header timing only, and fails unless all8 requests across two cycles return200.
It does not measure hydration, authenticated collection routes, or browser concurrency.
It is not a replacement for Playwright or evidence that issue129 is fixed.

On2026-12-05 a properly migrated isolated stack returned200 for all8 manual requests.
Cold full-response times for four public pages were0.39–6.62s; warm times0.03–0.19s.
The standalone probe without a database from the earlier session was invalid and is
not used for comparison. The reusable header-only probe passed against this healthy
stack and returned nonzero for a refused connection. The30-second browser failures
were not reproduced by this limited test; performance diagnosis remains open.
