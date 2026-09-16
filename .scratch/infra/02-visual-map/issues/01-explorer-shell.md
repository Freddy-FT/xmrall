# 01: Explorer shell with tabs, progression, theme, and diagram wiring

**What to build:** An openable single self-contained HTML page (the agreed scratch output path for the visual map) that presents an empty-but-navigable tabbed explorer: all tabs present in the spec's guided-progression order, prev/next controls walking that story, dark color-by-service canvas, and Mermaid.js loaded via CDN so every tab renders without errors. Placeholder diagrams are acceptable — this ticket delivers the navigable shell, not the content.

**Blocked by:** None (can start immediately).

**Status:** resolved

- [x] Page opens from a `file://` URL with no server and no build step; Mermaid.js loads via CDN and no tab shows a render error
- [x] Tab bar lists every planned diagram set in guided-progression order (Context → two-database split → gateway funnel → money flow → the rest → Gaps and Decisions) with prev/next walking the story in order
- [x] Dark high-contrast canvas with distinct hues for the Django control plane and the Go payment engine and muted tones for sidecars
- [x] No changes to either product service, their dependencies, schemas, or docs

Smoke pass: headless Chromium opened `.scratch/infra/02-visual-map/explorer.html`
from `file://`, walked all 11 tabs via Next (plus Prev walk-back), one rendered
SVG per tab, zero Mermaid errors, zero console errors. Code review: Standards
pass (spec exempts this page from the product style guide; single-file,
no product imports, CDN-only external ref), Spec pass after fixing review
findings (context placeholder no longer shows Go touching the Django DB,
dangling `django_client` class removed, state/gaps placeholders themed,
disabled 9.1–9.5 sub-nav chrome added as the ticket-05 seam).

**Owner note:** Skip all test/verification passes for this work — no test runs, no smoke pass, no typechecking. Eyeball the rendered page only.
