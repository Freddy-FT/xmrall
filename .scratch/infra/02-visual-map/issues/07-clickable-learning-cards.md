# 07: Clickable nodes with full learning cards

**What to build:** Every significant node across all explorer diagrams becomes clickable and opens a side detail panel with the full learning card: plain description, ID scheme, owning service and database, file-to-concept drill-downs with click-to-copy, related decisions, and related gaps.

**Blocked by:** 06 (poller detail, Webhook machine, Invoice tree).

**Status:** ready-for-agent

- [ ] Clicking representative nodes (an Organisation, a Wallet, an Invoice, the gateway, the poller, a Webhook row) opens the side panel with all six card sections populated correctly
- [ ] Drill-down entries resolve to the system map's file-to-concept index entries and copy on click; related decisions reference the D-number with its one-line rationale; related gaps warn where the model is currently wrong (e.g. effectively-plaintext view keys)
- [ ] All node and edge labels across every tab use exact canonical terms (Organisation with s, Wallet as tracking record, Payment never "transaction", Webhook delivery row distinct from the invoice lifecycle event)

**Owner note:** Skip all test/verification passes for this work — no test runs, no smoke pass, no typechecking. Eyeball the rendered page only.
