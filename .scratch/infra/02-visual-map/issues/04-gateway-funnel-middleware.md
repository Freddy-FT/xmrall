# 04: Gateway funnel and middleware chain

**What to build:** The explorer gains the boundary tab showing every Django-to-Go call funneled through the single gateway module, including the hidden transient-key loop-back for invoice reads, plus the public-API middleware chain drawn as stacked bars in enforcement order.

**Blocked by:** 03 (component sheets and ER split).

**Status:** ready-for-agent

- [x] Funnel diagram shows all gateway functions as arrows through one narrow gateway column between Django views and Go, with the invoice-read transient-key second call drawn as a loop-back
- [x] Middleware tab shows Bearer validation before Redis rate limiting before handler, with per-Organisation fixed-window counters, rate-limit headers, 429 plus Retry-After, and fail-open-on-Redis-down behavior
- [x] Wrong-Organisation access reads as not-found (never forbidden) wherever identity crosses the boundary

**Owner note:** Skip all test/verification passes for this work — no test runs, no smoke pass, no typechecking. Eyeball the rendered page only.
