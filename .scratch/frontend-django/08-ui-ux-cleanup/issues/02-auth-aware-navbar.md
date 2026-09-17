# 02 — Auth-aware navbar

**What to build:** The navbar reflects the visitor's auth state without any JavaScript. Guests see "Get started" (primary CTA) and "Log in" (secondary link). Authenticated users see a single "Dashboard" link in place of both. `DESIGN.md` is updated to document this behavior.

**Blocked by:** None — can start immediately

**Status:** resolved

- [x] Unauthenticated visitors see "Get started" (→ `/register/`) and "Log in" (→ `/login/`) in the navbar
- [x] "Log in" uses `.navbar__link` style, not `.navbar__cta`, so "Get started" remains the primary CTA
- [x] Authenticated users see a "Dashboard" link (→ `/dashboard/`) and neither "Get started" nor "Log in"
- [x] Auth branching is implemented with `{% if request.user.is_authenticated %}` — no JS or HTMX
- [x] `DESIGN.md` navbar section documents the auth-aware guest vs. authenticated states
