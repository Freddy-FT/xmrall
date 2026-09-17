# 03 — Enforce DESIGN.md anti-patterns across all templates and CSS

**What to build:** Every pattern banned in `DESIGN.md` is removed from `main.css` and all templates. The `rounded-xl` contradiction between the anti-patterns section and the dashboard section is resolved — the ban wins everywhere.

**Blocked by:** None — can start immediately

**Status:** resolved

- [x] `rounded-xl` / `rounded-2xl` on cards and panels replaced with `rounded-md` or no rounding
- [x] `shadow-xl` / `shadow-lg` on cards and panels replaced with `border` only
- [x] `text-xs font-semibold uppercase tracking-widest` labels have `uppercase` and `tracking-widest` removed together
- [x] Gradient banners removed from all non-index pages (hero page only)
- [x] `ring-1 ring-primary` featured card highlights replaced with a border color change where needed
- [x] `border-dashed` decorative dividers replaced with solid or removed
- [x] Blanket `tracking-tight` on headings removed; used intentionally only where appropriate
- [x] None of the above banned patterns remain in `main.css`
- [x] None of the above banned patterns remain in any template
- [x] `DESIGN.md` dashboard section updated: `.card` surface uses `rounded-md`, not `rounded-xl`
- [x] `DESIGN.md` anti-patterns section is authoritative and no longer contradicted elsewhere
