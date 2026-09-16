# 05: Five end-to-end sequence diagrams

**What to build:** The explorer gains a parent flows tab with per-flow navigation holding one sequence diagram for each end-to-end story: signup with Organisation mirroring, Wallet onboarding through chain-registration, idempotent Invoice creation, the Payment-detection to Webhook-delivery core loop, and credential plus config management.

**Blocked by:** 04 (gateway funnel and middleware chain).

**Status:** ready-for-agent

- [ ] All five sequences render with the system map's participant labels (browser, Django view/service/gateway, Go handler/service/database, LWS, River, merchant server, Redis)
- [ ] Invoice creation shows the idempotency-key check (same-body replay returns the existing Invoice, different body conflicts); the core loop shows transactional River enqueue and HMAC-signed delivery with signed headers; config flows show push-on-save with Django generating the secret and storing nothing
- [ ] Edge labels reuse the exact endpoint paths, header names, and ID examples from the system map

**Owner note:** Skip all test/verification passes for this work — no test runs, no smoke pass, no typechecking. Eyeball the rendered page only.
