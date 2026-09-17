Status: open
Blocked by: D5

## Codebase context

**Where the code lives:** Extend `frontend-django_v1/apps/organisations/` —
add webhook config views there (not in `billing`, since webhook endpoint URL
and secret are org-level settings, not billing objects). Add routes under
`/dashboard/settings/webhook/`.

**What already exists:**
- `apps/organisations/models.py` — `Organisation` model; add
  `webhook_url` and `webhook_secret` fields here (these are stored in
  Django's DB, not Go's — they are merchant-configured delivery preferences,
  not Go domain state).
- `apps/billing/` pattern established for live-proxy views — webhook config
  is different: it **is** stored in Django (the URL and secret are config,
  not data Go owns).
- The Go webhook worker reads the secret from the DB at delivery time — once
  Django stores it, Go needs to be able to fetch it. Decide whether Go fetches
  it from a Django endpoint or Django pushes it to Go on save; see gotchas.

**Gotchas:**
- `webhook_secret` must not be stored in plaintext — hash or encrypt it.
  The simplest approach consistent with the stack: generate a random secret,
  show it once at creation (same pattern as API keys), store a hashed or
  KMS-encrypted copy. Since Django has no KMS yet, store it as a Django
  `SECRET_KEY`-derived HMAC (use `django.core.signing` or `hmac` + `SECRET_KEY`).
  Flag this as a Known Gap if a production-grade approach is deferred.
- The webhook URL and secret are **org-scoped**, not user-scoped. One
  Organisation has at most one active webhook endpoint at a time.
- Go's webhook worker needs the secret at delivery time. Two options:
  (a) Django pushes the secret to Go via `go_client` on save, or
  (b) Go calls Django to fetch the secret at delivery time. Pick the option
  that keeps Go decoupled from Django at runtime — (a) is simpler and keeps
  Go independent. Add `push_webhook_config(org_id, url, secret)` to
  `go_client` if you go that route; document the decision in `DECISIONS.md`
  as a new entry.
- Regenerating the secret invalidates existing in-flight webhooks. The UI
  must make this explicit — confirm before regenerating.
- Tests: Django test client for the form; assert `webhook_secret` is never
  rendered in plain text after the one-time display.

## What to build

Merchants configure the HTTPS endpoint and secret xmrall uses to sign and
deliver webhook notifications. The URL and a derived secret are stored in
Django; the secret is shown once on generation. Go is notified of the
configuration so the webhook worker can sign deliveries.

## Acceptance criteria

- [ ] `Organisation` model gains `webhook_url` (URLField, nullable) and a
  stored representation of `webhook_secret` (never plaintext at rest)
- [ ] Migration for the new fields runs cleanly
- [ ] `GET /dashboard/settings/webhook/` — shows current endpoint URL and
  secret prefix (or "not configured"); allows editing the URL and
  regenerating the secret
- [ ] On first save or secret regeneration, the full secret is shown exactly
  once with a "copy now" warning; subsequent views show only a prefix or
  masked value
- [ ] Saving the config calls `go_client.push_webhook_config(org_id, url, secret)`
  so the Go worker has the current secret; `GoServiceError` is caught and
  shown as a form error
- [ ] Secret regeneration requires a POST (CSRF-protected) confirmation step
- [ ] New decision logged in `docs/DECISIONS.md` explaining the push-on-save
  vs. pull-at-delivery choice
- [ ] `pytest apps/organisations/tests.py -v` passes with mocked `go_client`
