# Vaultory

A premium collectibles collection management platform. Collectors build a personal digital vault
and track figures, statues, comics, and trading collectibles — what they own, what they have on
preorder, what they are still hunting, and what they have sold.

A collector can add a collectible with a photograph, browse their vault as a gallery, filter it by
status, correct anything they recorded wrongly, replace or remove a photograph, and delete an entry
for good. Accounts are their own: registration, email verification, and password reset, with every
vault private and enforced on the server.

The collection is presented as a visual gallery rather than an inventory table. That is the point
of the product, and it is written into the project's constitution.

**Contributing?** Start with [CONTRIBUTING.md](CONTRIBUTING.md): how work moves from issue to merge,
and the rules that are not negotiable.

## Repository layout

```text
backend/    Go service — domain, validation, authorization, persistence, image handling
frontend/   Next.js App Router — presentation only
specs/      Spec Kit artifacts: specification, plan, data model, contract, tasks
.specify/   Spec Kit configuration and the project constitution
```

`backend/` and `frontend/` are separate applications and communicate only over the REST contract in
`backend/api/openapi.yaml`. The frontend's request and response types are generated from that file;
it is the single source of truth for the seam.

## Governance

`.specify/memory/constitution.md` defines the engineering rules this project works to, and
supersedes informal convention where they conflict. [CONTRIBUTING.md](CONTRIBUTING.md#rules-that-are-not-negotiable)
summarises the ones that most often catch people out.

## Running it locally

### With Docker — the short way

Docker is the only prerequisite. No Go, no Node, no PostgreSQL, no migration tool.

```bash
make up
```

That starts the database, applies every migration, waits for them to finish, then starts the
backend and the frontend. Open <http://localhost:3000>.

```bash
make            # list every command
make watch      # start, and sync your edits into the running stack
make logs       # follow the logs
make down       # stop; your data is kept
make reset      # DESTROY all data, then stop
```

#### "The database is ahead of this checkout"

Run the stack on a branch that adds a migration — reviewing a pull request, say — then switch back,
and `make up` stops with that message instead of starting. Your data is intact. The database has
migrations this checkout does not know about, and only the branch that added them can undo them:

```bash
git switch <that branch>
make migrate-to VERSION=<the version make up printed>
git switch -
make up
```

Or simply carry on with that branch. Nothing is ever rolled back for you.

To change a port or any other value, create a `.env` beside `compose.yaml`. Compose reads it
automatically and it is gitignored, so your local settings never appear in a diff:

```bash
echo 'VAULTORY_DB_PORT=5433' >> .env    # if you already run PostgreSQL on 5432
```

Every variable has a development-only default documented inline in `compose.yaml`; there is nothing
you must set to get started.

### Without Docker — running from the host

Still supported. You need Go, Node, PostgreSQL, and `golang-migrate` installed:

```bash
createdb vaultory_dev
export VAULTORY_DATABASE_URL="postgres://$(whoami)@localhost:5432/vaultory_dev?sslmode=disable"
migrate -path backend/migrations -database "$VAULTORY_DATABASE_URL" up

# Shell 1
cd backend
export VAULTORY_SESSION_SECRET=dev-only-not-a-real-secret-change-me
export VAULTORY_TRUSTED_ORIGINS=http://localhost:3000,http://127.0.0.1:3000
go run ./cmd/vaultory-api

# Shell 2 — shells do not share exports; match Shell 1
export BETTER_AUTH_TRUSTED_ORIGINS=http://localhost:3000,http://127.0.0.1:3000
cd frontend && npm install && npm run dev
```

Full instructions, including every walkthrough that demonstrates the feature, are in
[specs/001-add-browse-collectibles/quickstart.md](specs/001-add-browse-collectibles/quickstart.md).

### Configuration this needs

| Variable | Used by | Notes |
|---|---|---|
| `VAULTORY_TRUSTED_ORIGINS` | backend | Required comma-separated HTTP/S origins, matching `BETTER_AUTH_TRUSTED_ORIGINS`. Compose shares one value between both services. No wildcard; invalid or missing values refuse startup. |
| `VAULTORY_SESSION_SECRET` | backend, frontend | The same value feeds both. **At least 32 characters** — the service refuses to start below that, because this is the only input to the signature it verifies. Required explicitly in production |
| `VAULTORY_AUTH_DB_PASSWORD` | frontend, provisioning | Password for the restricted `vaultory_auth` role. Required explicitly in production |
| `VAULTORY_BACKEND_ORIGIN` | frontend | Runtime origin for the API proxy and server-rendered Go calls. Defaults to `http://127.0.0.1:8080` on the host; Compose sets `http://backend:8080`. No build argument needed |
| `VAULTORY_PUBLIC_URL` | frontend | The origin collectors reach Vaultory on. Production only |
| `MAIL_HOST` / `MAIL_PORT` / `MAIL_FROM` | frontend | Where recovery mail is sent. Development points at Mailpit; production needs a real service |
| `MAIL_USER` / `MAIL_PASSWORD` | frontend | SMTP credentials. Production only, and required explicitly |

The frontend holds a database connection of its own, because the authentication library owns the
account and session tables. It connects as `vaultory_auth`, a role with privileges on those tables
and **no access to any collection table** — so a bug in the frontend cannot read a collection, and
that is enforced by PostgreSQL rather than by convention.

That role is created by a migration **without a password**, and given one at startup from
`VAULTORY_AUTH_DB_PASSWORD`. A credential inside a tracked migration is exactly what the
constitution forbids, and this repository is public. A `LOGIN` role with no password cannot
authenticate, so a missed provisioning step stops the frontend connecting rather than leaving an
open account.

### Reading mail in development

Vaultory sends verification and password-reset messages. Locally they go to **Mailpit**, which
starts with the rest of the stack:

```
http://localhost:8025
```

Mailpit holds messages in memory and has no outbound path, so nothing you send while developing can
reach a real inbox — not by accident and not by misconfiguration. No third-party account is needed.

### Becoming a collector

Register an account. That is all — there is no development back door any more.

Open <http://localhost:3000>, follow the call to action, and give an email address and a password
of at least 12 characters. You land in your own empty vault, and nothing in it is visible to anyone
else.

For cross-collector checks, register a second account in a private window. Two collectors are what
make the privacy rules exercisable: another collector's collectible answers **404, never 403**,
because a 403 would confirm it exists.

### Production images

`backend/Dockerfile` and `frontend/Dockerfile` build the shipped images; `compose.prod.yaml` exists
to verify them locally and is **not** a deployment artifact.

```bash
docker compose -f compose.prod.yaml build
```

The backend image is distroless — no shell, no package manager, non-root. It contains no mechanism
that issues a session without verifying a credential, because no such mechanism exists in any build
any more: the development resolver was deleted in feature 004, and the `production` build tag that
used to exclude it went with it. A binary that cannot verify a session refuses to start.

## Testing

With Docker:

```bash
make test        # backend: unit, integration, and contract suites
make test-origin-proxy     # isolated row/file refusal checks through the production-built proxy
make up && make test-e2e    # the browser suite against a running stack
```

`make test` runs against a throwaway database on tmpfs, never your development one. That is not a
convention to remember — the test services have no route to the development database at all. The
integration harness deletes every collectible, image, and submission before each test, so pointing
it at your own data would destroy your collection without warning. Verified rather than assumed:
a development database holding 658 collectibles was counted before and after a full `make test`
run and was unchanged.

`make test-origin-proxy` uses its own disposable Compose project, builds the production frontend,
and runs the source-policy matrix against Go and a throwaway database. It removes only that test
project and its volumes on exit. A separate visible CI job runs this matrix; the three required merge checks stay unchanged.

Tests that need a real database sit behind a build tag, because the guarantees they check — the
composite foreign key, submission-key uniqueness under concurrency, `numeric(12,2)` exactness —
live in the schema, and a fake would only assert that the Go code believes in them.

### Without Docker

```bash
cd backend  && go vet ./... && go build ./... && go test ./tests/unit/... ./internal/...
cd frontend && npm run lint && npm run typecheck && npm run build && npm run test

# The build-tagged suites are invisible to a plain `go vet`, so a signature change under
# internal/ can break them without anything here failing. This type-checks them with no database:
cd backend  && go vet -tags integration ./...   # type-check the integration and contract suites

export VAULTORY_TEST_DATABASE_URL="$VAULTORY_DATABASE_URL"
# -p 1 matters: both packages share one database, and `go test` runs packages in parallel.
cd backend && go test -tags=integration -p 1 ./tests/integration/... ./tests/contract/...
cd frontend && npm run test:e2e
```

The constitution requires all of these to pass before a feature is complete.

### On a pull request

The same suites run again in GitHub Actions, on every pull request and on pushes to `main`:

| Check | Required? |
|-------|-----------|
| Backend — vet, build, unit, and the tagged suites type-checked | yes |
| Frontend — lint, typecheck, unit, build | yes |
| Backend — integration and contract, via `make test` | yes |
| Origin policy — production proxy matrix | no, but it runs and is visible |
| Migrations — up, down, up | no, but it runs and is visible |
| Authorship — commits carry a noreply address | no, but it runs and is visible |
| Playwright — desktop, tablet, mobile | no, but it runs and is visible |

A merge is refused until the three required checks pass, and a branch behind `main` has to be
brought up to date first — a branch can pass its own checks and still break `main`.

The browser suite does not block because sixteen minutes would dominate every merge. It is worth
reading rather than ignoring: it is steadier on a runner than on a developer machine, and it has
caught defects the faster checks could not see.

The migration check applies every migration, reverses every one of them, and applies them again.
The constitution asks that schema changes be reversible with no exceptions, and the third step is
the one that earns the job: a `down` that drops more than its `up` created survives the reversal
and fails the re-apply. It runs against a PostgreSQL of its own, which is not an incidental
detail — `vaultory_auth` is a cluster-level role, so reversing against a cluster that also holds a
development database cannot drop it and leaves the database dirty.

The authorship check reads the author, committer and `Co-authored-by:` address of every commit on
the branch and refuses any that is not a GitHub `noreply` address. It exists because four commits
once reached `main` authored with an address belonging to a different GitHub account, which then
appeared in this repository's Contributors list — and removing it afterwards took a history
rewrite, a force push, and still could not reach the copies kept in `refs/pull/*`. The check runs
on pull requests only, which is the point: that is the last moment the branch can still be
rewritten freely.

An allowlist rather than a denylist, so no private domain is written into a public repository. If
you are refused, the message names the commit and the address, and `git config --get user.email`
is where to look first — note that running `git config` inside a linked worktree sets it for the
whole repository, which is how this happened.

## Working on it

Work starts as an issue, happens on its own branch, follows the Spec Kit specification cycle, and
lands through a pull request. [CONTRIBUTING.md](CONTRIBUTING.md) has the details.

State-changing Go API requests require a trusted `Origin`, or `Sec-Fetch-Site: same-origin` when Origin is absent. Recognized conflicting Fetch Metadata refuses the request. Source refusal returns a generic `403 invalid_origin` before session lookup or body decoding; ownership still returns 404. Intentional CLI/test write clients must send their configured Origin explicitly. GET, HEAD and OPTIONS remain exempt. See [the origin policy](specs/017-api-origin-protection/policy.md).
