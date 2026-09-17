# Issue tracker: Local Markdown

Issues and specs for this repo live as markdown files in `.scratch/`.

## Conventions

- Features are grouped by service: `.scratch/backend-go/`, `.scratch/frontend-django/`, and `.scratch/infra/`
- Each feature gets a numbered folder: `.scratch/<service>/<NN>-<feature-slug>/` — new features get the next number in that service's sequence. The number prefix is required even when creating a `spec.md` before tickets exist (e.g. `.scratch/frontend-django/07-dashboard-shell/spec.md`).
- **`spec.md`** — the spec for that feature. Input to `/to-tickets`. Do NOT implement from this file.
- **`issues/<NN>-<slug>.md`** — one ticket per file, numbered from `01`. Input to `/implement`. Each file has `Status: open|resolved` and acceptance criteria checkboxes.
- Triage state is recorded as a `Status:` line near the top of each issue file.
- Comments and conversation history append to the bottom under a `## Comments` heading.

## Which file does what skill consume

| File | Skill that consumes it |
|---|---|
| `spec.md` | `/to-tickets` |
| `issues/NN-slug.md` | `/implement` |

## When a skill says "publish to the issue tracker"

This repo uses a **local markdown tracker** — create the file under `.scratch/<service>/<NN>-<feature>/` following the conventions above.

Do NOT use `gh`, do NOT try GitHub Issues. Do NOT silently fall back to any other format if something goes wrong — stop and report the problem.

## Archive

Superseded flat-layout ticket trees live read-only under
`.scratch/_archive/` (`backend-go-v1/`, `frontend-django-v1/`). They are
kept for history only — never add new tickets there, and `/implement`
must not read from them. The active tracker is the per-feature layout
described above.

## When a skill says "fetch the relevant ticket"

Read the file at the referenced path. The user will normally pass the path or the issue number directly.

## Wayfinding operations

Used by `/wayfinder`. The **map** is a file with one **child** file per ticket.

- **Map**: `.scratch/<effort>/map.md` — the Notes / Decisions-so-far / Fog body.
- **Child ticket**: `.scratch/<effort>/issues/NN-<slug>.md`, numbered from `01`, with the question in the body. A `Type:` line records the ticket type (`research`/`prototype`/`grilling`/`task`); a `Status:` line records `claimed`/`resolved`.
- **Blocking**: a `Blocked by: NN, NN` line near the top. A ticket is unblocked when every file it lists is `resolved`.
- **Frontier**: scan `.scratch/<effort>/issues/` for files that are open, unblocked, and unclaimed; first by number wins.
- **Claim**: set `Status: claimed` and save before any work.
- **Resolve**: append the answer under an `## Answer` heading, set `Status: resolved`, then append a context pointer (gist + link) to the map's Decisions-so-far in `map.md`.
