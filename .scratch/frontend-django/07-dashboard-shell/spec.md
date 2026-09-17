# Spec: Django Dashboard Shell

## What this is

Make the Django frontend usable for a logged-in merchant. All the individual
views (wallets, API keys, invoices, webhook) exist and are wired to Go — but
there is no navigation shell, no authenticated landing page, and no account
management. This spec covers the full shell end-to-end.

---

## Shell layout

### Sidebar + main content
- Fixed left sidebar, main content area to the right.
- `hx-boost` on the sidebar for SPA-like nav swaps — but no-JS-first:
  every link must work as a full page load without JS.
- Sidebar contents (top to bottom):
  - **Logo / product name** — links to `/dashboard/`
  - **Payments** group
    - Wallets → `/dashboard/wallets/`
    - Invoices → `/dashboard/invoices/`
  - **Developer** group
    - API Keys → `/dashboard/api-keys/`
    - Webhook → `/dashboard/webhook/`
  - **Settings** → `/dashboard/settings/`
  - *(bottom of sidebar)* Logout button — plain POST form, no JS

### Responsive / mobile
- On small screens the sidebar collapses using a pure HTML/CSS checkbox
  hack — no JavaScript. Desktop-first default; sidebar toggles via a
  `<label for="sidebar-toggle">` hamburger.

---

## Dashboard home (`/dashboard/`)

Progressive — two layers rendered in one response, no separate HTMX call:

### Layer 1 — Setup banner (conditionally rendered)
Shown above everything else while any of the following are missing:
- No wallet registered
- No API key created
- No webhook URL configured

Banner lists each missing item as a checklist row with a direct link to the
relevant page. Banner disappears automatically once all three are satisfied
(server-side check on every render — no manual dismiss, no session state).

### Layer 2 — Payment activity (always shown)
- **Summary row**: total invoice count, count of `paid` invoices, count of
  `pending` invoices (data from Go `list_invoices`).
- **Recent invoices table**: last 5 invoices — invoice ID, amount (XMR),
  status, created-at. Links to individual invoice detail.
- If no invoices yet, show an empty state ("No invoices yet — create one via
  the API").

Data is fetched via `go_client.py` calls in the view. If Go is unreachable,
show an inline error and degrade gracefully (counts show "—", table empty).

---

## Settings page (`/dashboard/settings/`)

Two forms on one page, each independently submittable:

### Org name
- Single text field pre-populated with current org name.
- On save: update Django `Organisation.name` only — no Go sync needed.

### Account / profile
- Fields: first name, last name, email.
- **Email change flow**:
  1. Merchant submits new email.
  2. Django sends a verification link to the *new* email address.
  3. New email only activates when the merchant clicks the link (token-based,
     expiry: 24 h).
  4. Until confirmed the old email remains active.
  5. If the link expires the merchant must re-submit the form.
- Name changes save immediately (no email verification needed).

---

## Password reset

Standard forgot-password flow using Django's built-in `PasswordResetView`
family:

1. `/accounts/password-reset/` — merchant enters email, receives link.
2. `/accounts/password-reset/confirm/<uidb64>/<token>/` — sets new password.
3. Success/done pages.

"Forgot password?" link added to the login page.

---

## Email backend

- Production / staging: SMTP — configured via env vars:
  `EMAIL_HOST`, `EMAIL_PORT`, `EMAIL_HOST_USER`, `EMAIL_HOST_PASSWORD`,
  `EMAIL_USE_TLS` (bool).
- Local development: set `EMAIL_BACKEND=console` in `.env` to print emails
  to stdout instead of sending. Django's `ConsoleEmailBackend` used when that
  env var is present.
- `DEFAULT_FROM_EMAIL` env var controls the sender address.
- Used by: email verification (settings), password reset.

---

## Navigation active state

The current sidebar link is highlighted based on `request.path` — pure
template logic, no JS.

---

## Auth guards

All dashboard views already go through `OrgRequiredMixin`. Settings and
dashboard home follow the same pattern. Password reset and email confirmation
flows are unauthenticated (public by design).

---

## Out of scope for this spec

- Org member management / invites
- Plan / subscription UI
- Invoice creation from the UI (merchants create invoices via API)
- Two-factor authentication
- Social login
- Notification preferences
