# 02: Context and deployment diagrams

**What to build:** The first two content tabs of the explorer show the real whole-system context (merchant human, merchant server, Monero chain, both services each with their own database, plus Redis, monero-lws, monerod, and the KMS stub with labeled flows) and the real deployment picture (five compose containers with host ports, database volumes, and the Go-rebuild versus Django-hot-reload note), all rendered as Mermaid diagrams in the same single file.

**Blocked by:** 01 (explorer shell).

**Status:** ready-for-agent

- [x] Context tab renders actors, both services with their own database cylinders, all sidecars, and protocol-labeled edges using the exact terms, paths, and IDs from the system map
- [x] Deployment tab renders the five containers on one network bubble with host-port labels, volume cylinders, and the rebuild-versus-hot-reload callout
- [x] Shell navigation (tabs, prev/next, theme) still works with no regressions
