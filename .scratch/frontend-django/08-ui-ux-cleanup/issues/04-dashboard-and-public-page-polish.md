# 04 — Dashboard and public-page polish

**What to build:** Dashboard pages display timestamps in a readable format, every list or table that can be empty has a fallback message, all public pages consistently include navbar and footer, and auth pages are confirmed to match their spec (no navbar/footer, correct BEM classes).

**Blocked by:** None — can start immediately

**Status:** resolved

- [x] All `created_at` (and similar) timestamps on dashboard pages use Django's `|date` filter — no raw ISO strings visible to users
- [x] Every table or list on dashboard pages that can be empty shows a `.text-muted-foreground` fallback message
- [x] All public pages (index, pricing, docs, api_reference, webhook_events) include `{% include "partials/navbar.html" %}` and `{% include "partials/footer.html" %}`
- [x] No hardcoded Tailwind palette colors in public page templates (semantic tokens only)
- [x] Auth pages (login, register, password reset) have no navbar or footer included
- [x] Auth page BEM classes match the `auth-form` component definition in `DESIGN.md`
