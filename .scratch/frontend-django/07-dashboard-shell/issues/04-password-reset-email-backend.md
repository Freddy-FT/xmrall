Status: resolved

# 04 — Password reset + email backend

**What to build:** Wire Django's built-in password reset flow at `/accounts/password-reset/…` and configure the email backend from environment variables. A "Forgot password?" link appears on the login page. In development, setting `EMAIL_BACKEND=console` prints emails to stdout instead of sending — no SMTP config required locally. Both this flow and the email verification in ticket 03 share the same backend configuration.

**Blocked by:** None — can start immediately



- [x] `GET /accounts/password-reset/` renders an email input form
- [x] Submitting a valid email sends a reset link; submitting an unknown email shows the done page without revealing whether the address exists (Django's default behaviour)
- [x] Reset confirm link sets a new password and redirects to the complete page
- [x] All four password reset templates extend `base.html` and are visually consistent with login/register pages
- [x] "Forgot password?" link added to the login page pointing to the password reset URL
- [x] Email backend reads from `EMAIL_BACKEND` env var: `"console"` → `ConsoleEmailBackend`; anything else (or absent) → SMTP using `EMAIL_HOST`, `EMAIL_PORT`, `EMAIL_HOST_USER`, `EMAIL_HOST_PASSWORD`, `EMAIL_USE_TLS`
- [x] `DEFAULT_FROM_EMAIL` read from env var
- [x] Tests cover: reset email sent for known address, done page shown for unknown address (no error leaked), confirm link sets new password
