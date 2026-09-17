# 02: Write new hand-written main.css

**What to build:** Replace `frontend-django_v1/static/main.css` entirely with a hand-written stylesheet that implements the xmrall neobrutalist design system. The file must be self-contained — no `@import "tailwindcss"`, no `@apply`, no build step. `compiled.css` is deleted. Templates are not touched in this ticket.
(I also deleted the main.css so you can create the file from scratch)
The canonical reference for shadow values, spacing, font sizes, and the button interaction is `temp-stuff/index-16.html`. The style guide at `docs/xmrall-style-guide.md` resolves any gaps.

**Blocked by:** #01 (fonts must be on disk before `@font-face` can be wired up)

**Status:** resolved

### CSS variable tokens
```
--cream: #f7f2e7
--ink:   #17140f
--orange: #ff6600
--border-w: 4px
--border-w-sm: 3px
--shadow-offset: 7px
--shadow-offset-sm: 4px
--font-display: "Space Grotesk", sans-serif
--font-body:   "JetBrains Mono", monospace
```

### Section order
1. CSS variables / tokens
2. `@font-face` declarations (Space Grotesk 700, JetBrains Mono 400/500/700 — woff2 from `static/fonts/`)
3. Reset / base
4. Typography utilities (`.eyebrow`, `.section-heading`, etc.)
5. Buttons
6. Layout primitives (`.section-inner`, `.section`, etc.)
7. Public pages (navbar, hero, problem, solution, mission, closing CTA, footer)
8. Auth pages
9. Dashboard shell (sidebar, layout, mobile topbar)
10. Dashboard components (tables, badges, forms, cards)
11. Responsive breakpoints

### Key rules
- Shadow rule: `box-shadow: Xpx Xpx 0 0 var(--ink)` — blur is always `0`. Any non-zero blur violates the style guide.
- Button press-down on `:active`: `transform: translate(var(--shadow-offset-sm), var(--shadow-offset-sm))` + `box-shadow: 0 0 0 0 var(--ink)`, 70ms linear. Wrap in `@media (prefers-reduced-motion: no-preference)`.
- Sidebar: `background: var(--ink); color: var(--cream)`. ɱ glyph in wordmark: `color: var(--orange)`. Active nav link: orange left-border strip or orange background fill — pick one, apply it consistently.
- Badges — `badge--success` (PAID): `background: var(--orange); border: var(--border-w-sm) solid var(--ink); color: var(--ink)`. All other badge variants: `background: var(--cream); border: var(--border-w-sm) solid var(--ink); color: var(--ink)`. Badge text: uppercase, `font-family: var(--font-body)`, no border-radius.
- Tables: `<table>` has `border: var(--border-w) solid var(--ink)`; `<thead>` has `background: var(--ink); color: var(--cream)`; `<tr>` has `border-bottom: 2px solid var(--ink)`. No `box-shadow` on rows.
- Auth card: `transform: rotate(-0.7deg); border: var(--border-w) solid var(--ink); box-shadow: 10px 10px 0 var(--ink)`.
- Inputs: thick ink border (`var(--border-w-sm) solid var(--ink)`), cream background, no border-radius.

- [x] `static/main.css` contains no `@import "tailwindcss"` and no `@apply` anywhere
- [x] `static/compiled.css` is deleted
- [x] `@font-face` rules reference `static/fonts/` woff2 files from ticket 01
- [x] All design token variables defined at `:root`
- [x] All 11 sections present and clearly labelled with comments
- [x] Shadow blur is `0` in every `box-shadow` declaration
- [x] Button press-down animation works and respects `prefers-reduced-motion`
- [x] PAID badge is orange-filled; all other badge variants are cream-filled
- [x] `<thead>` has ink background and cream text in all table rules
- [x] Auth card has the rotate + hard shadow treatment
- [x] Sidebar styles use ink background with cream text and orange active indicator
- [x] No gradients anywhere in the file
- [x] No border-radius on interactive elements (buttons, inputs, badges, cards)
