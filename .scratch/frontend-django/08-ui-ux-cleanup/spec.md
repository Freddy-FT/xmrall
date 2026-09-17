# Spec: UI/UX Improvements and General Cleanup

**Status:** Draft  
**Area:** frontend-django  
**Scope:** Public pages, navbar, footer, auth pages, dashboard pages

---

## Background

The frontend has accumulated scaffolding noise and inconsistencies since the initial build:

- A dead `/home/` route serving a "Welcome to Geeksforgeeks" placeholder
- A navbar that is not auth-aware, with dead CTAs
- Stub pages linked from the nav that lead to empty dead-ends
- A contradiction in `DESIGN.md` between the anti-patterns section (bans `rounded-xl`) and the dashboard pages section (says cards use `rounded-xl`) — the ban must win
- Dashboard and auth pages may contain pattern violations from the anti-patterns list

---

## Goals

1. Remove the dead `/home/` route entirely
2. Make the navbar auth-aware without JavaScript (CSS-only, using Django template context)
3. Fix dead hero CTAs
4. Hide stub nav links until pages have real content
5. Enforce all `DESIGN.md` anti-patterns across every template and `main.css` — fix violations found, update `DESIGN.md` to resolve the `rounded-xl` contradiction
6. General polish across all four page families (public, auth, dashboard, stub pages)

---

## Detailed Requirements

### 1. Delete `/home/`

- Remove `path("home/", ...)` from `apps/pages/urls.py`
- Remove `home_page` view from `apps/pages/views.py`
- Delete `apps/pages/templates/home.html`
- No redirect needed — nothing links to it

### 2. Auth-aware navbar (no JavaScript)

The navbar is server-rendered. Django's `request.user.is_authenticated` is available in templates.

- **Unauthenticated:** show existing "Get started" CTA (→ `/register/`) plus a "Log in" link
- **Authenticated:** replace "Get started" and "Log in" with a single "Dashboard" link (→ `/dashboard/`)
- Use `{% if request.user.is_authenticated %}` in the template — no JS, no HTMX
- The "Log in" link should use `.navbar__link` style (not `.navbar__cta`) so "Get started" stays the primary CTA for guests
- `DESIGN.md` navbar section must be updated to document this behavior

### 3. Fix hero CTAs

In `apps/pages/templates/index.html`:

- "Start for free" → `{% url 'register' %}`
- "Read the docs" → `{% url 'docs' %}`

### 4. Hide stub nav links

Pages with no real content must not appear in the navbar dropdowns. Evaluate each linked page:

**Keep in nav (have or will have meaningful content):**
- Pricing (`/pricing/`) — even a basic pricing page is useful
- Documentation (`/docs/`) — linked from hero CTA, must exist
- API Reference (`/docs/api/`)
- Webhook Events (`/docs/webhooks/`)

**Remove from nav (pure stubs with no content):**
- About, Blog, Support, Status, Changelog, Roadmap

Routes and views for removed pages stay in place (direct linking still works). Only remove them from `navbar.html` dropdown menus.

If removing them empties a dropdown entirely, remove that dropdown too.

### 5. Enforce DESIGN.md anti-patterns

Audit every template and `main.css` against the banned patterns list. Fix all violations:

| Banned pattern | Fix |
|---|---|
| `rounded-xl` / `rounded-2xl` on cards/panels | Replace with `rounded-md` or no rounding |
| `shadow-xl` / `shadow-lg` on cards/panels | Replace with `border` only |
| `text-xs font-semibold uppercase tracking-widest` labels | Remove `uppercase` + `tracking-widest` together |
| Gradient banners on sub-pages | Hero only — remove from any non-index page |
| `ring-1 ring-primary` featured card highlight | Replace with border color change if needed |
| `border-dashed` decorative dividers | Replace with solid or remove |
| `tracking-tight` on every heading | Remove blanket application; use intentionally only |

Also fix the DESIGN.md contradiction:

- The anti-patterns section bans `rounded-xl` on cards
- The dashboard pages section says "Cards use `.card` surface (`rounded-xl`)"
- **Resolution:** `rounded-xl` is banned everywhere including `.card`. Update the dashboard section to say `rounded-md`.

Update `DESIGN.md` to reflect all changes made.

### 6. General polish — all page families

**Public pages (index, pricing, docs, api_reference, webhook_events):**
- Ensure all include `{% include "partials/navbar.html" %}` and `{% include "partials/footer.html" %}`
- No hardcoded Tailwind palette colors in templates

**Auth pages (login, register, password reset):**
- Confirm no navbar/footer (per spec — intentionally omitted)
- Confirm BEM classes match `auth-form` component definition in `DESIGN.md`

**Dashboard pages:**
- Audit for `rounded-xl`, `shadow-*`, and other banned patterns
- Date formatting: `created_at` timestamps should display in a human-readable format, not raw ISO strings (use Django's `|date` template filter)
- Empty states: every table/list that can be empty must have a `.text-muted-foreground` message

---

## Out of Scope

- Dark mode
- Mobile hamburger nav (deferred per DESIGN.md)
- JavaScript or HTMX behavior
- Writing real copy for stub pages (About, Blog, etc.)
- New features or data changes

---

## Acceptance Criteria

- [ ] `/home/` route, view, and template are deleted
- [ ] Navbar shows Login + Get started for guests; Dashboard for authenticated users; no JS used
- [ ] Hero CTAs point to `/register/` and `/docs/`
- [ ] No stub pages (About, Blog, Support, Status, Changelog, Roadmap) appear in nav dropdowns; their routes still exist
- [ ] All banned patterns from DESIGN.md are absent from `main.css` and all templates after cleanup
- [ ] DESIGN.md `rounded-xl` contradiction is resolved — ban wins, dashboard section updated
- [ ] Dashboard timestamps use a readable format (not raw ISO)
- [ ] All tables/lists with possible empty states have a fallback message
- [ ] All public pages that include the navbar also include the footer
- [ ] DESIGN.md navbar section updated to document auth-aware behavior
