# XmrAll Frontend — Design Document

**Status:** Living document  
**Last updated:** 2026-09-15  
**Author:** Freddy

---

## Context and Scope

XmrAll is a non-custodial Monero payment notification SaaS. The frontend is a server-rendered Django application (templates + hand-written CSS, no framework, no build step) that covers:

- **Public pages** — marketing/landing (index, pricing)
- **Auth pages** — login, register
- **Dashboard** — merchant org management, wallet tracking, webhook config, billing

This document defines the visual design language for the entire frontend so that every page looks and feels like it belongs to the same product. The single source of truth for styles is `static/main.css`.

---

## Goals

- One consistent design language across all pages and all apps
- Every color, border width, and shadow decision traced back to a CSS variable in `:root`
- New pages/components can be built by composing documented classes — no guessing
- Zero hardcoded colors outside the cream/ink/orange token set in component CSS — always use the tokens

## Anti-Patterns — Do Not Use

These patterns are banned because they are the primary signals that a site was AI-generated or built from a Tailwind UI / shadcn template. Avoid them in all new components.

| Pattern | Why it's banned |
|---|---|
| `rounded-xl` / `rounded-2xl` on cards | Heavy uniform rounding is the single biggest template tell. Use `rounded-md` max, or no rounding at all on content cards. |
| `shadow-xl` / `shadow-lg` on cards or panels | Dramatic drop shadows on cards are a Tailwind UI default copied into every AI-generated site. Use `border` only. |
| `text-xs font-semibold uppercase tracking-widest` labels | This combination (eyebrow labels, tier labels, footer headings, contact field labels) is in every AI Tailwind layout. Do not use `uppercase tracking-widest` together. |
| Gradient banners anywhere | There are no gradients in the design — not on the hero, not on sub-pages. Flat cream/ink/orange only. |
| `ring-1 ring-primary` to highlight a "featured" pricing card | The "highlight the middle card with a ring" pricing pattern is a meme. Use a border color change only if needed. |
| `border-dashed` decorative dividers | Dashed borders as decoration (e.g. between footer columns) read as template filler. Use solid or no divider. |
| `tracking-tight` on every heading | Apply letter-spacing intentionally, not as a blanket heading style. |

---

## Non-Goals

- Dark mode (deferred)
- Animation/motion library (plain CSS transitions only, press-down micro-interaction excepted)
- Component JS behavior (no JavaScript on purely visual concerns; HTMX only as progressive enhancement, e.g. `hx-boost` on dashboard nav)
- Mobile nav beyond the CSS checkbox sidebar toggle (no JS menu)

---

## Design Tokens

All tokens live in `static/main.css` under `:root`. Never reference raw hex or any color outside the three-token palette in component classes — always go through these tokens. Muted text uses `var(--ink)` at reduced opacity (per the style guide), never a separate gray.

### Color

| Token | Value | Usage |
|---|---|---|
| `--cream` | `#f7f2e7` | Page, card, and input backgrounds; text on ink surfaces |
| `--ink` | `#17140f` | Primary text, borders, hard offset shadows, sidebar/table-header backgrounds |
| `--orange` | `#ff6600` | Single accent: key CTAs, PAID badge fill, ɱ glyph, active-nav indicator |

Only these three colors. No gradients. No secondary palette.

### Borders and shadows

| Token | Value | Usage |
|---|---|---|
| `--border-w` | `4px` | Section dividers, cards, tables, navbar/sidebar frame |
| `--border-w-sm` | `3px` | Buttons, inputs, badges |
| `--shadow-offset` | `7px` | Large CTA shadow |
| `--shadow-offset-sm` | `4px` | Default component shadow |

Shadow rule: `box-shadow: Xpx Xpx 0 0 var(--ink)` — blur is always `0`. Button press-down on `:active` translates by the shadow offset and collapses the shadow, wrapped in `@media (prefers-reduced-motion: no-preference)`.

### Typography

| Token | Value | Usage |
|---|---|---|
| `--font-display` | `"Space Grotesk", sans-serif` | Headlines only, weight 700 |
| `--font-body` | `"JetBrains Mono", monospace` | Everything else: paragraphs, labels, buttons, captions |

Both families are self-hosted woff2 files in `static/fonts/` — no external font CDN.

### Spacing and Radius

No custom spacing tokens. No border-radius anywhere on components — cards, buttons, inputs, and badges are square. `rounded-xl`/`rounded-2xl` are banned outright (template cliche, see anti-patterns).

---

## Component Library

All components are BEM-named CSS classes in `static/main.css`. No inline styles. No `<style>` blocks in templates. No Tailwind classes anywhere — the dependency and its build step are removed.

---

## CSS Naming Convention

All classes follow **BEM** (Block Element Modifier):

```
.block                  — standalone component root
.block__element         — part of a block, separated by double underscore
.block__element--modifier  — variant of an element, separated by double dash
```

### Rules

| Rule | Good | Bad |
|---|---|---|
| Block root is a single word or hyphenated noun | `.auth-form`, `.navbar` | `.authForm` |
| Elements use `__` | `.auth-form__header` | `.auth-form-header` |
| Modifiers use `--` | `.payment-method--active` | `.payment-method-active` |
| No more than one `__` level | `.auth-form__footer-link` | `.auth-form__footer__link` |
| Global utilities (not tied to a block) use a plain prefix | `.btn-primary`, `.btn-link` | — |

### Examples from this project

```
.navbar                     block
.navbar__logo               element
.navbar__dropdown-menu      element (hyphenated name, one __ level)
.navbar__dropdown-item      element
.navbar__cta                element

.auth-form                  block
.auth-form__header          element
.auth-form__input           element
.auth-form__submit          element
.auth-form__footer-link     element (hyphenated name, one __ level)

.hero                       block
.hero__content              element
.hero__title                element
.hero__actions              element

.btn-primary                global utility (not BEM — no parent block)
.btn-link                   global utility
```

---

### Buttons

| Class | Appearance | Use |
|---|---|---|
| `.btn-primary` | Filled, orange bg, ink border + hard shadow | Main CTA — one per section max |
| `.btn-cta` | Large filled hero CTA, orange bg | Landing-page hero only |
| `.btn-sm` | Small cream button | Compact dashboard actions |
| `.btn-danger-sm` | Small ink button | Destructive dashboard actions |
| `.btn-link` | Text only, ink, underline | Secondary action alongside a `.btn-primary` |
| `.btn-link--inline` | `.btn-link` rendered inline | Links embedded in running text |
| `.navbar__cta` | Filled, orange bg | Top-right nav call-to-action |
| `.auth-form__submit` | Full-width filled, orange bg | Form submit inside auth cards |

**Rule:** Never use more than one `.btn-primary` in the same visual group. Pair it with `.btn-link` for a secondary option.

### Navigation — `.navbar`

Lives in `templates/partials/navbar.html`. Include it with `{% include "partials/navbar.html" %}`. Auth pages omit it intentionally.



```
.navbar                 — full-width bar, border-bottom
  .navbar__logo         — wordmark, bold, foreground
  .navbar__links        — hidden on mobile, flex row on md+
    .navbar__dropdown   — wrapper for hover-dropdown items
      .navbar__link     — label with optional chevron
      .navbar__dropdown-menu  — absolute panel, CSS-only open on :hover/:focus-within
        .navbar__dropdown-item
    .navbar__link       — plain link (no dropdown)
  .navbar__cta          — top-right CTA button (guest only)
```

Dropdowns are **CSS-only** (`:hover` + `:focus-within`). No JavaScript. Keyboard accessible via tab/focus.

#### Auth-aware states

The right-hand side of the navbar adapts to the visitor's auth state via `{% if request.user.is_authenticated %}` — no JavaScript or HTMX.

| State | Elements shown |
|---|---|
| Guest (unauthenticated) | "Log in" (`.navbar__link` → `/login/`) and "Get started" (`.navbar__cta` → `/register/`) |
| Authenticated | "Dashboard" (`.navbar__link` → `/dashboard/`) — both guest links are hidden |

"Log in" uses `.navbar__link`, not `.navbar__cta`, so "Get started" remains the sole primary call-to-action for guests.

### Footer — `.footer`

Lives in `templates/partials/footer.html`. Include it with `{% include "partials/footer.html" %}`. Auth pages omit it intentionally.

```
.footer                     — full-width bar, border-top
  .footer__body             — 4-column grid (2-col on mobile), max-width 1120px
    .footer__brand          — col-span-1: logo + tagline
      .footer__logo         — wordmark, bold, foreground
      .footer__tagline      — short description, muted-foreground
    .footer__col            — link column (Product, Developers, Company, …)
      .footer__col-heading  — uppercase label, xs, muted-foreground
      .footer__link         — individual link, sm, muted-foreground → foreground on hover
  .footer__bottom           — border-top bar
    .footer__bottom-inner   — flex row: copyright left, legal links right
      .footer__legal-links  — flex row of .footer__link items
```

Add more columns by adding `.footer__col` blocks inside `.footer__body`. Public pages that include the navbar **must** also include the footer.

### Auth Forms — `auth-form`

```
.auth-page                  — full-screen centering wrapper
  .auth-form                — block: card panel (max-w-md)
    .auth-form__header      — element
      .auth-form__heading   — element
    .auth-form__alert       — element: error/warning banner (yellow)
    .auth-form__fields      — element
      .auth-form__field     — element: label wrapper (grid, gap-2)
        .auth-form__label   — element
        .auth-form__input   — element
    .auth-form__submit      — element: submit button
    .auth-form__footer      — element
      .auth-form__footer-link  — element
```

Auth pages do **not** include the navbar. They are self-contained full-screen views.

### Hero — `.hero`

```
.hero                   — full-viewport section, cream, ink bottom border
  .hero-inner           — left-offset column, max-width 680px
    .wordmark           — Space Grotesk wordmark with orange ɱ .glyph
    .hero-headline      — large tight display headline
    .hero-sub           — supporting paragraph
    .hero-actions       — flex row of actions
      .btn-cta
      .btn-link
    .hero-note          — small muted note
```

The hero is the only full-viewport brand moment. No gradients anywhere on the site.

### Invoice Detail — `.invoice-detail`

```
.invoice-detail             — dl wrapper, flex-col gap, sm text
  .invoice-detail__label    — dt: xs semibold muted-foreground, no uppercase
```

Used on the invoice detail dashboard page. Labels are small uppercase mono eyebrow labels — the banned combo is `uppercase` *with* `tracking-widest` (see anti-patterns); these carry neither blanket tracking nor `text-xs` sizing.

---

## Page Patterns

### Public pages (index, pricing, etc.)

- Include `navbar` at top
- Hero section directly below navbar
- Background: flat cream everywhere, no gradients
- Include `footer` at bottom
- No auth form, no sidebar

### Auth pages (login, register)

- No navbar, no footer
- Full-screen `auth-page` centering wrapper
- Single `auth-form` card
- Footer link to the other auth page

### Dashboard pages

- Sidebar layout in `templates/dashboard_base.html`: `.dashboard-layout` > `.dashboard-layout__sidebar` + `.dashboard-layout__main` (topbar + `.dashboard-layout__content`)
- Sidebar: ink background, cream text, grouped nav (`.sidebar-nav-link`, active = orange left-border strip), logo (`.sidebar-logo`), POST-form logout (`.sidebar-logout`)
- Mobile sidebar toggle is a pure-CSS checkbox hack (`#sidebar-toggle`); its rules live in `main.css` §9, never in a `<style>` block
- Same tokens and button classes apply
- Cards use `.card` surface (cream, ink border, hard shadow, square corners)
- Tables use `.data-table` (ink `<thead>`, 2px ink row borders, no row shadows); PAID badge is orange-filled, all other badges cream-filled

---

## Alternatives Considered

### Tailwind component libraries (Flowbite, daisyUI)

Rejected. They ship their own design tokens that conflict with XmrAll's token set and add third-party class naming conventions that make the codebase harder to reason about. Rolling our own hand-written BEM classes keeps full control with zero build step.

### CSS variables directly in HTML (no component classes)

Rejected for component classes. BEM component classes keep the HTML clean (one semantic class name per element) and ensure each component definition is co-located in `main.css` rather than scattered across templates.

### JavaScript-driven dropdowns

Rejected for the nav. `:hover`/`:focus-within` covers the use case without a JS dependency. If a component needs genuine interactivity (e.g., modals, toasts), HTMX will be used as progressive enhancement — not for layout behavior.

---

## Cross-Cutting Concerns

### Consistency enforcement

- `main.css` is the single file for all component classes. No `<style>` blocks in templates. No inline `style=` attributes.
- New components must be added to `main.css` and documented here before use.
- Hardcoded colors outside cream/ink/orange are banned in component definitions. No exceptions — muted text uses `var(--ink)` at reduced opacity.

### Accessibility

- All interactive elements must be keyboard-reachable (`:focus-visible` ink outline).
- Color contrast: ink on cream passes WCAG AA; muted text must stay at-readable opacity (≥ 0.6 on cream).
- Form inputs use `<label>` wrapping (not `for`/`id`) — co-located label and input.

### Adding new tokens

New colors are not added — the palette is locked to cream/ink/orange by the style guide. For a new structural token (border width, shadow offset), define it in `:root` in `static/main.css`, add a row to the token table above, and use it from component rules. There is no build step.

### Adding new components

1. Define BEM class in `main.css` under the appropriate section comment.
2. Use only existing tokens — no new hardcoded values.
3. Add the component to the relevant section in this document.
4. Use it in the template.

---

## Building CSS

There is no build. `static/main.css` is hand-written and served directly via `{% static 'main.css' %}`. Edit it, reload the page, done. No npm install, no watcher, no compiled output — `tailwindcss` is not in `package.json` and `static/compiled.css` must not exist.
