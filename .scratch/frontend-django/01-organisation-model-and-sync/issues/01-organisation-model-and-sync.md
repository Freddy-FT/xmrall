Status: resolved
Blocked by: None

## Codebase context

**Where the code lives:**
- `frontend-django_v1/apps/organisations/models.py` — `Organisation` model has
  a broken `make_org_id` (uses `uuid.uuid7` as a reference, not a call) and
  uses `UUIDField` as PK instead of a `TextField` with `org_<uuid>` format.
  Fix both without creating a data-loss migration on existing rows.
- `frontend-django_v1/apps/accounts/services.py` — `sync_org_to_go` currently
  just prints; replace it with a real call through `core/go_client.py` (which
  will be created in issue D2; stub it here with a `print` or a no-op import
  guard until D2 lands).

**What already exists:**
- `register_user_and_org` in `services.py` — creates `User`, `Organisation`,
  and `Membership` in one atomic transaction, then calls `sync_org_to_go`
  on commit.
- `Membership` model already references `Organisation` by FK.
- `test_services.py` — `test_registration` uses `@pytest.mark.django_db` and
  already passes (guard against breaking it).
- Settings split: `config/settings/{base,development,production,test}.py`.

**Gotchas:**
- **D1 (Locked):** Organisation ID must be `org_<uuid>` — a TEXT PK, not a
  UUID field. The migration must cast or recreate the column; test the
  migration path carefully.
- `uuid.uuid7` is not in Python's stdlib (3.13). Use `uuid.uuid4` until a
  decision is made, or add the `uuid6` package — check `pyproject.toml` first.
- `Organisation.id` is referenced by `Membership.organisation` FK — changing
  the PK type requires updating the FK column in the same migration.
- The `sync_org_to_go` stub must be call-safe even when the Go service is
  unreachable (development, tests). Wrap the import so tests don't fail on
  a missing `GO_SERVICE_URL` env var.
- Tests: `pytest frontend-django_v1/` with `pytest-django`; no additional
  test runner setup needed — `pyproject.toml` already configures it.

## What to build

Fix the Organisation model so IDs are `org_<uuid>` TEXT primary keys matching
the cross-boundary ID scheme (D1), and harden `sync_org_to_go` so it is
wired to the real `go_client` call site (even if the client itself is a stub
for now). This is the prerequisite for all Django→Go integration work.

## Acceptance criteria

- [x] `Organisation.id` is a `CharField`/`TextField` PK minted as `org_<uuid>`
  using a correctly invoked `uuid4()` call
- [x] Migration runs cleanly from a fresh `manage.py migrate`
- [x] `Membership.organisation_id` FK column is updated to `TEXT` in the same
  migration
- [x] `sync_org_to_go` calls `go_client.sync_organisation(org_id, name)`
  (stubbed or real — must not raise in tests when `GO_SERVICE_URL` is unset)
- [x] `test_registration` still passes: `pytest apps/accounts/test_services.py -v`
- [x] New test asserts the created Organisation ID starts with `org_`
