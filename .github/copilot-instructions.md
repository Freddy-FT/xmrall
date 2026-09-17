# xmrall — Agent Instructions

## What this is

Non-custodial Monero payment notification SaaS for merchants.
See `docs/ARCHITECTURE.md` (topology/stack), `CONTEXT.md` (glossary),
`docs/DECISIONS.md` (locked decisions).

## IMPORTANT — .scratch/ file rules

`.scratch/` has two distinct file types. Never confuse them:

| File | Purpose | What to do with it |
|---|---|---|
| `.scratch/*/spec.md` | Spec — describes what to build | Feed to `/to-tickets` only, never implement directly |
| `.scratch/*/issues/NN-slug.md` | Ticket — one vertical slice to build | Feed to `/implement` only |

If a skill is explicitly named in the request (e.g. `/to-tickets`, `/code-review`), run that skill regardless of which file was passed.

**After a grilling session: stop. Do not implement, do not write code, do not create files. Wait for the user to explicitly call `/to-spec`.**


## After any change

Update docs in the same session — never defer:

- **Closed an open decision** (`Status: Open` in `DECISIONS.md`) → flip it to
  `Status: Locked` and write the Why.
- **Introduced a new domain entity or term** → add an entry to
  `DOMAIN-MODEL.md` following the existing format (owned-by, ID scheme,
  distinguish-from).
- **Changed topology, stack, or the public/internal API surface** → update
  `ARCHITECTURE.md`.
- **Resolved a Known Gap** listed in `ARCHITECTURE.md` → remove it from that
  list.

If you're working from a `.scratch/` issue file, also tick off the completed
acceptance-criteria checkboxes. Before flipping `Status: resolved`, run
`/code-review` — both Standards and Spec axes must pass.

## IMPORTANT. DO NOT OVERLOOK!!! Working from a `.scratch/*/issues/` ticket

A ticket file (`issues/NN-slug.md`) is already a complete spec — it has acceptance
criteria, codebase context, and gotchas. **Implement it directly.** Do NOT
run it through brainstorming → writing-plans → subagent setup. That chain
is for vague ideas that need design work; a ticket file with checkboxes is
not that. Read the docs, read the relevant code, implement, tick the boxes.

## Before any change

Read `CONTEXT.md`, `docs/ARCHITECTURE.md`, and `docs/DECISIONS.md` first.
Terminology must match `CONTEXT.md` exactly — if a concept isn't there yet, stop
and ask before inventing a name. Locked decisions (`Status: Locked` in
`docs/DECISIONS.md`) are not up for re-debate inline.

### Design

If working on UI or UX in django frontend read `frontend-django_v1/docs/xmrall-style-guide.md`.

Coding standards, design philosophy, and Go conventions: `docs/agents/coding-standards.md`.

## Grilling mode
When running /grilling, /grill-me, /grill-with-docs, or /triage, ask one question at a time instead of the default full-frontier rounds. Wait for my answer before asking the next question.

## Agent skills

### Issue tracker

Local markdown. Structure: `.scratch/backend-go/<NN>-<feature>/` and `.scratch/frontend-django/<NN>-<feature>/`. See `docs/agents/issue-tracker.md`.

**Never fall back to writing local files when a skill says "publish to the issue tracker." If the tracker is unavailable or unauthenticated, stop and report the blocker — do not silently substitute a `.scratch/` file.**

### Domain docs

Single-context repo. Read `docs/DOMAIN-MODEL.md`, `docs/DECISIONS.md`, and `docs/ARCHITECTURE.md` before exploring. See `docs/agents/domain.md`.