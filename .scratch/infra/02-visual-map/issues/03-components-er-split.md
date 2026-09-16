# 03: Component sheets and two-database ER split

**What to build:** The explorer gains one component sheet per service (Django apps with the single-gateway deep-module boundary marked, Go packages with the manual-DI note, each module showing its key functions) and the two ER diagrams side by side with the no-shared-database gap drawn as an explicit labeled void rather than whitespace.

**Blocked by:** 02 (context and deployment diagrams).

**Status:** ready-for-agent

- [ ] Django sheet shows accounts, organisations, billing, and pages apps plus the gateway boundary; Go sheet shows org, wallet, apikey, invoice, payment, lws, webhook, and middleware packages, each with key functions
- [ ] Django ER shows the User–Membership–Organisation triangle and the Organisation–Subscription–Plan chain; Go ER shows org-to-wallets/api-keys/invoices and invoice-to-Payments/webhooks arrows; the gap between the diagrams is labeled no shared database, no cross-database foreign keys, string-ID correlation only
- [ ] Every primary key is annotated with its ID scheme and the prefix-visibility rationale; canonical terms only (Organisation, Wallet as tracking record, Payment never "transaction")

**Owner note:** Skip all test/verification passes for this work — no test runs, no smoke pass, no typechecking. Eyeball the rendered page only.
