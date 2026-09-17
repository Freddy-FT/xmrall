# Docker Compose local dev environment

**Status:** resolved

---

## Problem Statement

Starting the full xmrall stack locally requires running the Django service, Go service, two Postgres databases, and Redis by hand — each with its own setup steps and env vars. There is no single command to boot everything. This slows down onboarding and day-to-day development.

## Solution

Add a `docker-compose.yml` at the repo root (and a Go `Dockerfile`) so that `docker compose up` starts every local-dev service in one command. Databases are migrated automatically on startup. Django source is volume-mounted so `runserver` picks up edits without a rebuild. The Go service is a compiled binary; rebuild with `docker compose up --build` when Go code changes.

## User Stories

1. As a developer, I want to run `docker compose up` from the repo root, so that all services start without manual steps.
2. As a developer, I want Django and Go Postgres databases to be provisioned automatically, so that I don't have to create them by hand.
3. As a developer, I want Django migrations to run automatically on startup, so that the schema is always current without a separate command.
4. As a developer, I want Go migrations to run automatically on startup, so that the Go DB schema is ready immediately.
5. As a developer, I want Redis to start as part of the stack, so that Go rate-limiting and any future Django caching work out of the box.
6. As a developer, I want Django source files to be volume-mounted into the container, so that template and Python changes are reflected immediately without rebuilding.
7. As a developer, I want each service to wait for its dependencies (Postgres, Redis) to be healthy before starting, so that startup ordering issues don't cause crashes.
8. As a developer, I want a single `.env.example` at the repo root documenting every env var, so that I know what to set for local dev.
9. As a developer, I want `docker compose down -v` to cleanly tear everything down, so that I can reset to a clean state.
10. As a developer, I want the Go service to expose port 3000 and Django to expose port 8000, so that local URLs match the existing convention.
11. As a developer, I want the two Postgres instances on different host ports (5432 for Django, 5433 for Go), so that I can connect to them directly with a DB client without conflict.

## Implementation Decisions

- **New file: `docker-compose.yml`** at the repo root, defining services: `django-db`, `go-db`, `redis`, `django`, `go`.
- **New file: `backend-go_v1/Dockerfile`** — multi-stage: `golang:1.26-alpine` build stage compiles the binary; `alpine` final stage runs it. Migrations folder is copied into the final image so `golang-migrate` (already wired in `main.go`) can run on startup.
- **Django Dockerfile** (`frontend-django_v1/dockerfile`) already exists and is reused as-is.
- **Django settings for Docker**: a new `config/settings/docker.py` that extends `base.py`, sets `DATABASES` to Postgres via individual env vars (`DB_HOST`, `DB_NAME`, etc.), sets `ALLOWED_HOSTS = ['*']`, and sets `DEBUG = True`. Django container uses `DJANGO_SETTINGS_MODULE=config.settings.docker`. This avoids touching `development.py` (which stays SQLite for non-Docker local work).
- **Django command in compose**: `sh -c "python manage.py migrate && python manage.py runserver 0.0.0.0:8000"` — migrate then runserver.
- **Go command in compose**: the compiled binary runs directly; `main.go` already calls `runMigrations` on startup, so no extra entrypoint needed.
- **Healthchecks**: `django-db` and `go-db` use `pg_isready`; `redis` uses `redis-cli ping`. `django` and `go` depend on their respective DB (and Redis for Go) with `condition: service_healthy`.
- **`LWS_URL`** is required by the Go config struct but LWS is out of scope. Set it to a dummy value (`http://localhost:1234`) in the env file — the Go service starts fine; LWS calls will fail but the poller is a background goroutine and won't crash the server.
- **Volumes**: named volumes `django-db-data` and `go-db-data` for Postgres persistence across restarts. Django source mounted at `/app` so runserver hot-reloads. Staticfiles excluded from the source mount (collected at build time).
- **New file: `.env.example`** at repo root listing every env var with safe local-dev defaults, clearly noting which are dummy/insecure.
- **No production hardening** in this compose file (no resource limits, no secrets management, no SSL) — this is local dev only.

## Testing Decisions

The meaningful test is integration-level: the whole stack boots and each service is reachable.

- **Test seam**: `docker compose up --wait` exits 0 (all containers healthy) and:
  - `curl -s http://localhost:8000` returns a non-5xx response (Django up + migrated)
  - `curl -s http://localhost:3000/internal/v1/` returns a response (Go up + migrated)
- No unit tests are appropriate for infrastructure config.
- Verify by running the stack manually after implementation.

## Out of Scope

- monerod, monero-lws, and any Monero chain services.
- Production docker-compose or Kubernetes manifests.
- CI integration of the compose stack.
- Hot-reload for Go (e.g. `air`) — rebuild with `--build` flag.
- Redis for Django caching/sessions — Redis is included in the stack but Django is not wired to use it yet.
- Fixing the existing `production.py` bug (undefined `env` object).

## Further Notes

- `LWS_URL` remains required in the Go config struct (it's `required` in the struct tag). For local dev it is set to a dummy value. If LWS becomes truly optional in future, the struct tag should change — that is a separate concern.
- Django `development.py` is intentionally left on SQLite so developers who run outside Docker are not affected.
