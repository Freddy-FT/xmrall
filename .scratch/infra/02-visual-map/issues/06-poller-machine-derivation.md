# 06: Poller detail, Webhook machine, and Invoice derivation tree

**What to build:** The explorer gains the three mechanism tabs that make the money flow exact: the background poller loop with all its branches, the Webhook delivery state machine with its retry schedule, and the Invoice status derivation shown as a decision tree over summed Payments, amount due, and expiry.

**Blocked by:** 05 (end-to-end sequences).

**Status:** ready-for-agent

- [x] Poller diagram shows the timed tick, per-Wallet chain fetch, mempool skipping, duplicate no-op on the per-Invoice chain-transaction pair, status derivation, and enqueue-or-silently-skip branches, plus the known multi-Invoice-per-Wallet simplification note
- [x] Webhook machine shows pending to delivered on success, pending with the seven-step retry schedule otherwise, failed after the attempts ceiling, with one row per event updated in place across retries
- [x] Invoice tree derives paid, overpaid, pending, underpaid, and expired purely from summed Payments, amount due, and expiry — status visibly never stored

**Owner note:** Skip all test/verification passes for this work — no test runs, no smoke pass, no typechecking. Eyeball the rendered page only.
