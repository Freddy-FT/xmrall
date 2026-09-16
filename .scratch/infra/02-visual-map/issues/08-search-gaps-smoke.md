# 08: Global search, gaps overlay, and full smoke pass

**What to build:** The explorer gains global search over exact terms, paths, and IDs that navigates to every match with node highlighting and card opening, Known Gaps surfaced both as warning badges pinned on the affected diagrams and as a dedicated Gaps and Decisions tab, and a recorded full smoke pass proving the whole page — the single verification seam for this work.

**Blocked by:** 07 (clickable learning cards).

**Status:** ready-for-agent

- [ ] A search for a probe term (e.g. a prefixed ID example, an endpoint path, a decision ID) lists every matching tab and node; selecting a match navigates there, highlights the node, and opens its card
- [ ] Warning badges sit inline where each gap bites (plaintext view keys and secrets, unauthenticated internal surface, oversimplified multi-Invoice matching) and the dedicated tab enumerates every gap and all thirteen decisions with return links to the affected diagrams
- [ ] Recorded smoke pass in the ticket comments: file opened from `file://`, all tabs walked via prev/next with zero Mermaid errors, probe searches and probe cards verified, footer source-of-truth precedence note present

**Owner note:** Skip all test/verification passes for this work — no test runs, no smoke pass, no typechecking. Eyeball the rendered page only.
