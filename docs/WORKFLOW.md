# xmrall Development Workflow

This document describes the end-to-end workflow for turning an idea into
merged code. It is a map of skills, not a list of rules — read it once,
then let `CLAUDE.md` and the individual skill files do the rest.

---

## The main flow: idea → ship

```
/grill-with-docs  →  [/prototype?]  →  /to-spec  →  /to-tickets  →  /implement
```

### 1. `/grill-with-docs` — sharpen the idea

Runs a `/grilling` session while simultaneously applying `/domain-modeling`
to capture ADRs and glossary entries as decisions are settled.

Use this as the default entry point for any new feature, change, or
technical decision. Keep this step in the **same unbroken context window**
as `/to-spec` and `/to-tickets` — don't compact or clear until after
`/to-tickets`, so all three build on the same thinking.

(Not working in a repo? Use `/grill-me` instead — same interview, stateless.)

### 2. Branch: can you settle every question in conversation?

If a question needs a runnable answer — state, business logic, a UI you
have to see — detour:

1. **`/handoff`** out into a fresh session / new directory.
2. **`/prototype`** to answer the question with throwaway code.
3. **`/handoff`** back what you learned, and reference it from the original thread.

If everything can be settled on paper, skip the detour.

### 3. Branch: multi-session build?

- **Yes** → `/to-spec`, then `/to-tickets` (vertical-slice tickets with blocking
  edges). Work tickets blockers-first; each `/implement` starts fresh from the
  ticket file.
- **No** → `/implement` right here, in the same context window.

Either way `/implement` drives `/tdd` internally (red-green slice by slice),
then closes with `/code-review` before committing.

**Gate: run `/code-review` before marking any ticket `resolved`.** Two axes,
parallel sub-agents:

- **Standards** — does it follow `docs/agents/coding-standards.md` and
  `docs/CONVENTIONS.md`?
- **Spec** — does it satisfy the acceptance criteria in the ticket?

Both axes must pass. Only then flip `Status: resolved` in the ticket file.
Do this per ticket, not just at the end of the feature.

### Context hygiene and the smart zone

Keep steps 1–3 in one unbroken context window. The limit is the **smart
zone** (~150k tokens): if a session approaches it before `/to-tickets`,
`/compact` at the nearest phase boundary rather than pushing on degraded
reasoning.

---

## On-ramps

Starting situations that generate work and merge onto the main flow.

- **Bugs and requests piling up** → **`/triage`**. Moves incoming issues through
  triage roles and produces agent-ready tickets for `/implement` to pick up.
  Only for issues you *didn't* create — tickets from `/to-tickets` are already
  agent-ready, don't triage them.

- **Something's broken** → **`/diagnosing-bugs`**. For hard bugs, intermittent
  flakes, or regressions. It refuses to theorise until it has a tight feedback
  loop (one command that already goes red on *this* bug), then fixes with a
  regression test.

---

## When to use `/wayfinder` instead

Use `/wayfinder` as the entry point when the idea is **too large or too
fog-bound for one grilling session** — typically when:

- the destination itself isn't agreed yet,
- multiple linked decisions must be resolved before any spec makes sense, or
- the work spans more sessions than a single agent context can hold.

`/wayfinder` charts a **shared map of decision tickets** on the issue
tracker and resolves them one at a time. Once the map is clear — every
blocking decision ticket resolved — hand off into the normal loop:

```
/wayfinder (until map is clear)  →  /to-spec  →  /to-tickets  →  /implement
```

---

## Codebase health

Not feature work — upkeep.

**`/improve-codebase-architecture`** surfaces deepening opportunities. Picking
one generates an idea you take into the main flow at `/grill-with-docs`.
`/codebase-design` is the vocabulary bench you design the chosen one on;
both `/tdd` and `/improve-codebase-architecture` speak it.

---

## Phase boundaries

At the boundary between two phases you have five options:

| Option | When to reach for it |
|---|---|
| **Continue** | Nothing here hurts what's next — the default; rule it out first |
| **`/clear`** | Nothing here matters to what's next at all |
| **`/handoff`** | New harness, new directory, a colleague, or forking a side task mid-phase |
| **Subagent** | Tightly-scoped task that benefits from its own window |
| **`/compact`** | Compress this context and seed a fresh session with it |

Make the decision **at** a boundary. Mid-phase, continue or split the rest
into subagents.

---

## Quick-reference skill descriptions

| Skill | What it does |
|---|---|
| `/grill-with-docs` | Relentless design interview that also produces ADRs and glossary entries; stateful, leaves a paper trail |
| `/grill-me` | Same interview as `/grill-with-docs` but stateless — for when there's no repo underneath |
| `/grilling` | Core interview primitive: rounds of all-frontier questions with recommended answers |
| `/domain-modeling` | Pins down ubiquitous language, flags ambiguities, writes ADRs |
| `/prototype` | Throwaway program that answers one design question; kept on a `prototype/<name>` branch |
| `/handoff` | Writes a portable markdown file to cross a phase/directory boundary or hand off to a colleague |
| `/to-spec` | Synthesizes a settled conversation into a spec on the issue tracker |
| `/to-tickets` | Breaks a spec into tracer-bullet tickets with blocking edges |
| `/implement` | Implements tickets using `/tdd`; calls `/code-review` before committing |
| `/tdd` | TDD primitive: one red-green slice at a time; used inside `/implement` |
| `/code-review` | Two-axis review: Standards + Spec, parallel sub-agents |
| `/triage` | Moves incoming issues through triage roles into agent-ready tickets |
| `/diagnosing-bugs` | Hard-bug loop: tight feedback loop first, theory second; fixes with a regression test |
| `/wayfinder` | Maps a fog-bound effort as decision tickets; resolves until route is clear |
| `/improve-codebase-architecture` | Surfaces deepening opportunities; generates ideas for the main flow |
| `/codebase-design` | Deep-module vocabulary for designing a module's shape |
| `/compact` | Compresses context and seeds a fresh session with it |
| `/clear` | Empties the window when nothing here matters to what's next |
| `/research` | Investigates a question against primary sources; saves findings as Markdown |
| `/wait-what` | Re-pitches a message that didn't land |
| `/wizard` | Generates an interactive bash wizard for manual provisioning steps |
| `/to-questionnaire` | Turns an unanswerable decision into a questionnaire for a human stakeholder |

