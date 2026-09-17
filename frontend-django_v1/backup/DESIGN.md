# XmrAll Frontend — Design Document

**Status:** Living document  
**Last updated:** 2026-07-06  
**Author:** Freddy

---

## Context and Scope

XmrAll is a non-custodial Monero payment notification SaaS. The frontend is a server-rendered Django application (templates + Tailwind CSS) that covers:

- **Public pages** — marketing/landing (index, pricing)
- **Auth pages** — login, register
- **Dashboard** — merchant org management, wallet tracking, webhook config, billing

This document defines the visual design language for the entire frontend so that every page looks and feels like it belongs to the same product. The single source of truth for styles is `static/main.css`.

---

## Goals

- One consistent design language across all pages and all apps
- Every color, radius, shadow, and spacing decision traced back to a CSS variable in `@theme`
- New pages/components can be built by composing documented classes — no guessing
- Zero hardcoded Tailwind color classes (`slate-*`, `indigo-*`, etc.) in component CSS — always use semantic tokens

## Anti-Patterns — Do Not Use

These patterns are banned because they are the primary signals that a site was AI-generated or built from a Tailwind UI / shadcn template. Avoid them in all new components.

| Pattern | Why it's banned |
|---|---|
| `rounded-xl` / `rounded-2xl` on cards | Heavy uniform rounding is the single biggest template tell. Use `rounded-md` max, or no rounding at all on content cards. |
| `shadow-xl` / `shadow-lg` on cards or panels | Dramatic drop shadows on cards are a Tailwind UI default copied into every AI-generated site. Use `border` only. |
| `text-xs font-semibold uppercase tracking-widest` labels | This combination (eyebrow labels, tier labels, footer headings, contact field labels) is in every AI Tailwind layout. Do not use `uppercase tracking-widest` together. |
| Gradient page-header banners (`from-muted to-background`) on every sub-page | The hero has a gradient. Sub-pages do not. One gradient per site. |
| `ring-1 ring-primary` to highlight a "featured" pricing card | The "highlight the middle card with a ring" pricing pattern is a meme. Use a border color change only if needed. |
| `border-dashed` decorative dividers | Dashed borders as decoration (e.g. between footer columns) read as template filler. Use solid or no divider. |
| `tracking-tight` on every heading | Apply letter-spacing intentionally, not as a blanket heading style. |

---

## Non-Goals

- Dark mode (deferred — `--color-lightningcss-dark` slot is reserved but unused)
- Animation/motion library (plain CSS `transition-*` only)
- Component JS behavior (no JavaScript, no HTMX on purely visual concerns)
- Mobile-responsive nav (hamburger menu deferred)

---

## Design Tokens

All tokens live in `static/main.css` under `@theme`. Never reference raw hex or Tailwind palette colors in component classes — always go through these tokens.

### Color

| Token | Value | Usage |
|---|---|---|
| `background` | `#ffffff` | Page background |
| `foreground` | `#18181b` | Primary text, high-contrast elements |
| `muted` | `#f4f4f5` | Subtle surface backgrounds (hero gradient, input bg) |
| `muted-foreground` | `#71717a` | Secondary / hint text |
| `border` | `#e4e4e7` | All borders, dividers |
| `ring` | `#6b7a9a` | Focus rings |
| `card` | `#ffffff` | Card/panel surfaces |
| `card-foreground` | `#18181b` | Text on card surfaces |
| `primary` | `#1e2433` | CTA buttons, links, active states |
| `primary-hover` | `#2d3a4f` | Hover state for primary |
| `primary-foreground` | `#ffffff` | Text on primary backgrounds |
| `secondary` | `#1f6f68` | Secondary actions (future use) |
| `secondary-hover` | `#185650` | Hover state for secondary |
| `secondary-foreground` | `#ffffff` | Text on secondary backgrounds |

### Typography

| Token | Value | Usage |
|---|---|---|
| `font-geist` | GeistVF, sans-serif | Body font, all text |

All text uses Geist Variable. Weight is expressed via Tailwind utilities (`font-medium`, `font-semibold`, `font-bold`).

### Spacing and Radius

No custom spacing tokens. Use Tailwind's default scale. Radii in use:

| Pattern | Class | Where |
|---|---|---|
| Small | `rounded-md` | Inputs, buttons, cards, panels — maximum radius in use |
| Large | `rounded-xl` | Reserved — do not use (template cliche) |
| Pill | `rounded-full` | Reserved — not in use |

---

## Component Library

All components are BEM-named CSS classes in `static/main.css`. No inline styles. No Tailwind classes in HTML unless there is no defined component class for that element.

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
| `.btn-primary` | Filled, `primary` bg | Main CTA — one per section max |
| `.btn-link` | Text only, `primary` color | Secondary action alongside a `.btn-primary` |
| `.navbar__cta` | Filled, `foreground` bg | Top-right nav call-to-action |
| `.auth-form__submit` | Full-width filled, `primary` bg, `rounded-md` | Form submit inside auth cards |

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
  .navbar__cta          — top-right pill button
```

Dropdowns are **CSS-only** (`:hover` + `:focus-within`). No JavaScript. Keyboard accessible via tab/focus.

### Footer — `.footer`

Lives in `templates/partials/footer.html`. Include it with `{% include "partials/footer.html" %}`. Auth pages omit it intentionally.

```
.footer                     — full-width bar, border-top
  .footer__body             — 4-column grid (2-col on mobile), max-w-7xl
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
.hero                   — section, gradient from muted → background
  .hero__content        — centered max-w-3xl, large vertical padding
    .hero__title        — 5xl/6xl bold
    .hero__subtitle     — lg muted-foreground
    .hero__actions      — centered flex row
      .btn-primary
      .btn-link
```

---

## Page Patterns

### Public pages (index, pricing, etc.)

- Include `navbar` at top
- Hero section directly below navbar
- Background: `background` / `muted` gradient on hero only
- Include `footer` at bottom
- No auth form, no sidebar

### Auth pages (login, register)

- No navbar, no footer
- Full-screen `auth-page` centering wrapper
- Single `auth-form` card
- Footer link to the other auth page

### Dashboard pages (future)

- Will use a sidebar layout (class names TBD: `.dashboard-layout`, `.sidebar`, `.main-content`)
- Same tokens and button classes apply
- Cards use `.card` surface (`bg-card`, `border-border`, `rounded-xl`)

---

## Alternatives Considered

### Tailwind component libraries (Flowbite, daisyUI)

Rejected. They ship their own design tokens that conflict with XmrAll's token set and add third-party class naming conventions that make the codebase harder to reason about. Rolling our own BEM classes over Tailwind `@apply` keeps full control.

### CSS variables directly in HTML (no `@apply`)

Rejected for component classes. `@apply` keeps the HTML clean (one semantic class name per element) and ensures the component definition is co-located in `main.css` rather than scattered across templates.

### JavaScript-driven dropdowns

Rejected for the nav. `:hover`/`:focus-within` covers the use case without a JS dependency. If a component needs genuine interactivity (e.g., modals, toasts), HTMX will be used as progressive enhancement — not for layout behavior.

---

## Cross-Cutting Concerns

### Consistency enforcement

- `main.css` is the single file for all component classes. No `<style>` blocks in templates.
- New components must be added to `main.css` and documented here before use.
- Hardcoded Tailwind palette colors (`slate-*`, `red-*`, etc.) are banned in component definitions. Exceptions: one-off utility colors with no semantic equivalent (e.g., `bg-yellow-100` for the alert banner) must be commented with a reason.

### Accessibility

- All interactive elements must be keyboard-reachable (`:focus-visible` ring via `ring-ring` token).
- Color contrast: `foreground` on `background` and `primary-foreground` on `primary` both pass WCAG AA.
- Form inputs use `<label>` wrapping (not `for`/`id`) — co-located label and input.

### Adding new tokens

Edit `@theme` in `static/main.css`, add a row to the Color table above, and recompile Tailwind (`uv run python manage.py tailwind build` or equivalent).

### Adding new components

1. Define BEM class in `main.css` under the appropriate section comment.
2. Use only existing tokens — no new hardcoded values.
3. Add the component to the relevant section in this document.
4. Use it in the template.
