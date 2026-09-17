# 01 — Remove dead `/home/` route and fix hero CTAs

**What to build:** The GFG placeholder at `/home/` is fully removed from the codebase. The landing page hero CTAs point to real destinations. Stub pages that have no content are removed from navbar dropdowns (routes stay intact so direct links don't break).

**Blocked by:** None — can start immediately

**Status:** resolved

- [x] `path("home/", ...)` removed from `apps/pages/urls.py`
- [x] `home_page` view removed from `apps/pages/views.py`
- [x] `apps/pages/templates/home.html` deleted
- [x] Hero "Start for free" CTA resolves to `/register/`
- [x] Hero "Read the docs" CTA resolves to `/docs/`
- [x] About, Blog, Support, Status, Changelog, Roadmap are absent from all navbar dropdown menus
- [x] Routes and views for the removed pages still exist (direct links still resolve)
- [x] Any dropdown that becomes empty after removal is itself removed
