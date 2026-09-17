# Domain Docs

How the engineering skills should consume this repo's domain documentation when exploring the codebase.

## Before exploring, read these

This is a single-context repo. Read:

- `CONTEXT.md` — the ubiquitous language glossary (canonical term list)
- `docs/DECISIONS.md` — locked and open architectural decisions (ADRs)
- `docs/ARCHITECTURE.md` — topology, stack, and public API surface
- `docs/DOMAIN-MODEL.md` — extended entity descriptions and ID schemes

If any of these files don't exist, proceed silently.

## Use the glossary's vocabulary

When your output names a domain concept (in an issue title, a refactor proposal, a hypothesis, a test name), use the term as defined in `docs/DOMAIN-MODEL.md`. Don't drift to synonyms the glossary explicitly avoids.

## Flag locked decisions

If your output would contradict a `Status: Locked` entry in `docs/DECISIONS.md`, surface it explicitly rather than silently overriding.
