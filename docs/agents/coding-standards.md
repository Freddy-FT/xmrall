# Coding Standards & Design Philosophy

Read before writing or reviewing any code in this repo.

---

## Two lenses — apply both, don't collapse them into one idea

1. **Domain-Driven Design** — organizes *domain concepts*. Django apps
   (`accounts`, `organisations`, `wallets`, `billing`) and Go packages
   (`internal/wallet`, `internal/org`, `internal/lws`) are subdomains
   within xmrall's single bounded context — not separate bounded
   contexts themselves, since `CONTEXT.md` deliberately enforces one
   shared meaning per term across both services.

2. **Deep modules** (Ousterhout, *A Philosophy of Software Design*) —
   organizes *code boundaries*. A good module hides substantial
   implementation behind a simple interface; a shallow one has an
   interface about as complex as what it does. `core/go_client.py`
   (`docs/DECISIONS.md`, D4) is this project's canonical example:

   ```python
   # Preferred — one call, complexity hidden:
   result = go_client.create_wallet(org_id, address, view_key)
   # go_client.py owns retries, timeouts, auth headers, and error translation.
   # Callers only ever see: success, or a typed GoServiceError.
   ```

   ```python
   # Avoid — caller has to know internals to use it correctly:
   resp = requests.post(url, headers=build_auth_headers(), timeout=5)
   if resp.status_code == 503:
       time.sleep(1)
       resp = requests.post(url, headers=build_auth_headers(), timeout=5)
   # every caller now re-implements retry/auth/error handling slightly differently
   ```

## Concrete rules

- **Information hiding**: a design decision (retry policy, error format,
  serialization scheme) lives in exactly one module. If a change needs
  two unrelated files edited to stay consistent, that's leakage — pull
  it behind a shared interface instead.
- **The change-amplification test**: before finishing a change, ask "if
  this decision changes later, how many files need to change?" One is
  the goal; more is a signal to refactor toward a shared interface.
- **Pull complexity downward**: business logic lives in `services.py`
  (Django) or the relevant `internal/<domain>` package (Go), never in
  views, models, or HTTP handlers. Handlers/views are thin: parse input,
  call one service method, format output.
- **Define errors out of existence** where possible, rather than adding
  another `if` branch for a special case. If a special case can't be
  designed away, isolate its handling in one place.
- **Comments explain the *why* and the interface contract**, not the
  *what*. A module's docstring should let someone use it correctly
  without reading its implementation.

## Locked decisions

`docs/DECISIONS.md` — `Status: Locked` means don't relitigate. `Status: Open`
means input is welcome. Check it before proposing any architectural change.

## Go-specific conventions

See `docs/CONVENTIONS.md`.
