# 03: Migrate base templates and remove Tailwind

**What to build:** Wire the new stylesheet into the Django templates and strip out all remaining Tailwind dependency. After this ticket the app renders entirely from the hand-written `main.css` with no npm tooling required.

Child templates already use BEM-style semantic classes and need no markup changes. The work is concentrated in the two base templates and `package.json`.

**Blocked by:** #02 (new `main.css` must exist before the link tag is changed)

**Status:** resolved

### Template changes

`templates/base.html`:
- `<link>` tag: change `compiled.css` → `main.css`
- `<body class="flex flex-col min-h-screen">` → remove Tailwind classes; add a semantic class (e.g. `public-body`) targeted by the new CSS
- `<main class="flex-1 flex flex-col">` → remove Tailwind classes; use a semantic class or element rule from the new stylesheet

`templates/dashboard_base.html`:
- `<link>` tag: change `compiled.css` → `main.css`
- `<body class="min-h-screen bg-background text-foreground">` → remove Tailwind classes; the new CSS targets `body` directly or via `.dashboard-body`
- `<div class="dashboard-layout flex min-h-screen">` → the `flex min-h-screen` utilities are removed; `.dashboard-layout` is already a class targeted by the new CSS
- `<aside class="dashboard-layout__sidebar fixed ... flex w-64 flex-col bg-sidebar border-r border-border transition-transform md:relative md:translate-x-0">` → strip Tailwind utilities; layout behaviour moves to `.dashboard-layout__sidebar` rules in the new CSS
- `<div class="flex h-14 items-center px-6 border-b border-border">` (logo container) → strip utilities; use `.sidebar-logo` or equivalent semantic class
- `<nav>`, `<div class="border-t border-border px-4 py-4">` (logout area), `<div class="flex flex-1 flex-col min-w-0">` (main area), `<header>` (mobile topbar), `<main id="main-content" class="flex-1 p-6">` → strip all Tailwind utilities from each; layout is driven by the new CSS rules
- `<span class="text-orange-500 font-bold text-lg">XmrAll</span>` (sidebar wordmark) and `<span class="font-semibold text-orange-500">XmrAll</span>` (mobile topbar) → replace with a semantic class (e.g. `.wordmark`) with ɱ glyph styled orange via the new CSS; or inline the ɱ glyph directly

### package.json
- Remove `tailwindcss` and `@tailwindcss/cli` from `dependencies`

### Verification
- Run the full Django test suite (`python manage.py test` or equivalent); all existing tests must pass
- Manually verify public landing page, login page, and dashboard invoice list render without visual regressions

- [x] `base.html` `<link>` references `main.css`
- [x] `dashboard_base.html` `<link>` references `main.css`
- [x] No Tailwind utility classes remain in `base.html`
- [x] No Tailwind utility classes remain in `dashboard_base.html`
- [x] `package.json` has no `tailwindcss` or `@tailwindcss/cli` entries
- [x] Full Django test suite passes with no new failures
- [x] Public landing page renders without errors
- [x] Login page renders without errors
- [x] Dashboard (invoice list) renders without errors
