# Spec: Neobrutalist CSS Reskin

Status: ready-for-tickets

---

## Problem Statement

The Django frontend does not reflect the xmrall visual identity. The current stylesheet uses Tailwind v4 with a soft warm-neutral theme, Geist font, and conventional SaaS UI patterns (rounded badges, soft shadows, symmetric layouts). This makes the product look indistinguishable from dozens of other SaaS dashboards and conflicts with the neobrutalist / comic aesthetic defined in the xmrall style guide. Merchants and visitors encounter a visual language that does not match the brand's intention: raw, confident, and hand-built-looking.

---

## Solution

Replace the entire CSS layer with a hand-written stylesheet that implements the xmrall style guide exactly: cream / ink / orange palette, Space Grotesk headlines, JetBrains Mono body, thick ink borders, hard flat offset shadows, and an ink-background sidebar. Remove Tailwind and its build step entirely. The new stylesheet is a single `main.css` served directly with no compilation.

---

## User Stories

1. As a visitor to the public landing page, I want to see the neobrutalist design applied consistently, so that the product looks intentional and distinct from generic SaaS.
2. As a visitor, I want the page fonts to load from the server rather than an external CDN, so that the page is fast and has no render-blocking external requests.
3. As a visitor, I want every distinct content block to have a thick ink border and a hard flat shadow, so the page reads as a series of deliberate, comic-panel elements.
4. As a visitor, I want the layout to be deliberately asymmetric and left-aligned rather than centered, so the page feels hand-placed rather than template-generated.
5. As a visitor, I want the Monero ɱ glyph to be the only ornamental element — no icons, no illustrations, no stock images — so the visual weight comes entirely from typography and color.
6. As a merchant logging in, I want the login page to use a tilted, bordered card with a hard ink shadow, so the auth experience is on-brand from first contact.
7. As a merchant resetting my password, I want all auth pages (password reset, confirm, complete) to share the same styled card treatment as the login page.
8. As a merchant using the dashboard, I want the sidebar to have an ink background with cream text, so navigation is visually distinct from the content workspace.
9. As a merchant using the dashboard, I want the active sidebar link to be clearly highlighted using the orange accent, so I always know where I am.
10. As a merchant using the dashboard, I want the ɱ wordmark in the sidebar to use the orange accent, so the brand mark is present and consistent.
11. As a merchant scanning my invoice list, I want the PAID badge to have an orange fill with an ink border, so paid invoices are immediately scannable at a glance.
12. As a merchant scanning my invoice list, I want all non-paid badges (pending, underpaid, overpaid, expired, and any other state) to use a cream fill with an ink border and no color fill, so the visual hierarchy puts PAID first.
13. As a merchant scanning my invoice list, I want badge text to be uppercase monospace, consistent with the label/eyebrow treatment in the style guide.
14. As a merchant using any dashboard table, I want table headers to have an ink background and cream text, so column labels are structurally distinct from data rows.
15. As a merchant using any dashboard table, I want rows to have ink bottom borders between them, so the table reads as a structured grid without the visual noise of box-shadows on every row.
16. As a merchant using a form in the dashboard, I want form inputs to have thick ink borders and a cream background, consistent with the neobrutalist style.
17. As a merchant, I want all buttons across the app to exhibit the comic press-down interaction (shift + shadow collapse on :active), so interactions feel physical and deliberate.
18. As a merchant on mobile, I want the sidebar to remain accessible via the pure-CSS checkbox toggle already in place, so the mobile experience is preserved.
19. As a developer, I want no Tailwind dependency in `package.json`, so there is no npm install or build step required to develop or deploy the frontend CSS.
20. As a developer, I want `main.css` to be served directly without compilation, so the CSS pipeline has zero moving parts.
21. As a developer, I want a single `main.css` separated into clearly labelled sections, so the style system is auditable in one file.
22. As a developer, I want Space Grotesk and JetBrains Mono woff2 files self-hosted in `/static/fonts/`, so there is no external font CDN dependency.
23. As a developer, I want all Tailwind utility classes removed from every template, so there is no residual Tailwind dependency hiding in markup.

---

## Implementation Decisions

### CSS pipeline
- Remove `tailwindcss` and `@tailwindcss/cli` from `package.json`. `node_modules/` can be deleted entirely once removed.
- `main.css` becomes the directly-served stylesheet. `compiled.css` is deleted.
- Both `base.html` and `dashboard_base.html` update their `<link>` to reference `main.css`.
- No PostCSS, no autoprefixer, no build step.

### Fonts
- Self-host Space Grotesk (weight 700) and JetBrains Mono (weights 400, 500, 700) as woff2 files in `/static/fonts/`.
- Add `@font-face` rules at the top of `main.css`, matching the pattern already used for Geist in the current file.
- Remove Geist and GeistMono font files and their `@font-face` rules.
- Google Fonts `<link>` tags are not used; no external font requests.

### CSS variables (design tokens)
```
--cream: #f7f2e7
--ink:   #17140f
--orange: #ff6600
--border-w: 4px          (panels, cards, tables)
--border-w-sm: 3px       (badges, inputs, small elements)
--shadow-offset: 7px     (cards, modals)
--shadow-offset-sm: 4px  (buttons, smaller elements)
--font-display: "Space Grotesk", sans-serif fallback
--font-body:   "JetBrains Mono", monospace fallback
```
No other color variables. No gradient tokens.

### Shadow rule
`box-shadow: Xpx Xpx 0 0 var(--ink)` — blur radius is always `0`. Any shadow with a non-zero blur is a violation of the style guide.

### Button interaction
On `:active`: `transform: translate(var(--shadow-offset), var(--shadow-offset))` + `box-shadow: 0 0 0 0 var(--ink)`. Duration 70ms linear. Respects `prefers-reduced-motion`.

### Dashboard sidebar
- Background: `var(--ink)`. Text: `var(--cream)`.
- Right border: `var(--border-w) solid var(--ink)` is redundant against an ink background — use a subtle cream/10% border or none.
- ɱ glyph in the wordmark: `var(--orange)`.
- Active nav link: orange accent (background fill or left border strip — choose one treatment and keep it consistent).
- The existing pure-CSS checkbox mobile toggle is preserved unchanged.

### Status badges
- `badge--success` (PAID): `background: var(--orange); border: var(--border-w-sm) solid var(--ink); color: var(--ink)`.
- All other badge variants (`badge--neutral`, `badge--warning`, `badge--info`, `badge--muted`): `background: var(--cream); border: var(--border-w-sm) solid var(--ink); color: var(--ink)`.
- Badge text: uppercase, `font-family: var(--font-body)`, no border-radius.

### Tables
- `<table>`: `border: var(--border-w) solid var(--ink)`.
- `<thead>`: `background: var(--ink); color: var(--cream)`.
- Row borders: `border-bottom: 2px solid var(--ink)` on `<tr>`. No `box-shadow` on rows.
- Numeric/ID cells: `font-family: var(--font-body)` (already handled by `data-table__td--mono` class).

### Auth pages
- Full neobrutalist treatment: single centered card, `transform: rotate(-0.7deg)`, `border: var(--border-w) solid var(--ink)`, `box-shadow: 10px 10px 0 var(--ink)`.
- Cream background. Card background white or cream (match `index-16.html` modal pattern).

### Template class names
- Base templates (`base.html`, `dashboard_base.html`) have Tailwind utilities in structural HTML elements (`flex`, `min-h-screen`, `bg-background`, etc.). These are replaced with semantic CSS rules targeting the element or a new class.
- Child templates already use semantic BEM-style classes (`data-table`, `badge`, `sidebar-nav-link`, etc.) and require minimal changes — only CSS definitions change, not markup.

### Single CSS file structure (section order)
1. CSS variables / tokens
2. `@font-face` declarations
3. Reset / base
4. Typography utilities (`.eyebrow`, `.section-heading`, etc.)
5. Buttons
6. Layout primitives (`.section-inner`, `.section`, etc.)
7. Public pages (hero, problem, solution, mission, closing CTA)
8. Auth pages
9. Dashboard shell (sidebar, layout, topbar if any)
10. Dashboard components (tables, badges, forms, cards)
11. Responsive breakpoints

---

## Testing Decisions

### What makes a good test for this feature
This is a CSS reskin. There is no new business logic. A good test confirms that every template still renders without Django errors after class names in the base templates change — not that the visual output is correct (that is verified manually against the style guide checklist).

### Seam
The existing Django `TestCase` + `self.client.get(reverse(...))` pattern used throughout `apps/billing/tests.py`. Run the full existing test suite after the migration. A passing suite confirms no template syntax was broken by the class name changes in base templates.

No new behavioral seams are needed. The CSS file itself is not exercised by automated tests — correctness is verified manually using the style guide's quick checklist.

### Prior art
`apps/billing/tests.py` — `WalletListViewTests`, `WalletCreateViewTests` and similar: `setUp` with login, `self.client.get(reverse(...))`, `assertContains`. This pattern already covers every template-rendering view.

### Manual verification checklist (from style guide)
Before calling the reskin complete, every page must pass:
- [ ] Only cream / ink / orange used, no gradients
- [ ] Headlines in Space Grotesk 700 with tight tracking; body in JetBrains Mono
- [ ] Every distinct block has a thick ink border + a flat, non-blurred offset shadow
- [ ] Layout is asymmetric, not centered or evenly gridded (public pages)
- [ ] Any rotation is within -3°/+6°
- [ ] No soft shadows, glows, or gradients anywhere
- [ ] Badge: PAID is orange-filled; all others are cream-bordered only
- [ ] Dashboard sidebar: ink background, cream text, orange ɱ glyph
- [ ] Button press-down interaction works on all CTAs

---

## Out of Scope

- Changes to Go backend or any Go templates
- Copy/content changes to any page
- New pages or new routes
- Responsive breakpoints beyond the existing mobile/desktop split already in `dashboard_base.html`
- Dark mode
- Any HTMX interaction changes
- The landing page (`pages` app, if separate from Django) — only the Django-rendered templates are in scope
- Animation beyond the button press-down interaction
- Accessibility improvements beyond what the existing templates already provide

---

## Further Notes

- The `index-16.html` file in `temp-stuff/` is the canonical reference implementation for the design system. Its CSS is the source of truth for shadow values, spacing, font sizes, and the button interaction. When in doubt, match it.
- The style guide lives at `docs/xmrall-style-guide.md`. Any CSS decision not covered by this spec should be resolved by reading the style guide, not by inventing new patterns.
- The `backup/` directory in the Django frontend contains an older CSS snapshot. It is not authoritative.
- Once Tailwind is removed, `node_modules/` in `frontend-django_v1/` serves no purpose. It can be deleted from the repo if no other tooling depends on it.
