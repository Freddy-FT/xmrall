Status: resolved

# 01 — Dashboard layout shell

**What to build:** A persistent sidebar layout that wraps every authenticated dashboard view. Merchants see a fixed left sidebar with grouped navigation (Payments, Developer, Settings), a logout button, and a highlighted active link — all without JavaScript. On small screens the sidebar collapses via a pure-CSS checkbox toggle. All existing dashboard templates switch to extend this shell, so every page gets the nav for free.

**Blocked by:** None — can start immediately



- [x] `dashboard_base.html` created; provides fixed left sidebar and a main content block
- [x] Sidebar groups: **Payments** (Wallets, Invoices), **Developer** (API Keys, Webhook), **Settings**, plus logo/product name at the top and a POST-form logout at the bottom
- [x] Active nav link highlighted using `request.path` — pure template logic, no JS, no extra view context
- [x] Mobile hamburger toggle works via HTML/CSS checkbox hack; no JavaScript required; every link degrades to a full page load without JS
- [x] `hx-boost` on the sidebar `<nav>` for SPA-like swaps when HTMX is present
- [x] All existing dashboard templates (wallets list/create, API keys list/created, invoices list/detail, webhook config/saved) updated to extend `dashboard_base.html`
- [x] Manual smoke test: navigating between all dashboard pages shows the sidebar and updates the active link correctly
