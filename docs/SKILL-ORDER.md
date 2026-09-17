# xmrall — Skill Call Order

Quick reference. Full rationale: `docs/WORKFLOW.md`.

---

## Normal feature

```
/grill-with-docs
  └── /to-spec
        └── /to-tickets
              └── (per ticket, repeat until all resolved)
                    /implement
                      ├── /tdd
                      └── /code-review   ← gate: both axes pass before Status: resolved
```

## Fog-bound / huge work

```
/wayfinder
  └── (resolve each decision ticket, then)
        /to-spec
          └── /to-tickets
                └── (per ticket)
                      /implement
                        ├── /tdd
                        └── /code-review
```

## Already have a .scratch/ ticket

```
/implement
  ├── /tdd
  └── /code-review
```

No grilling, no spec, no tickets — the file is already the spec.

---

## When to reach for other skills

| Situation | Skill |
|---|---|
| Need a fact from docs/external sources | `/research` |
| "How should this look/behave?" question | `/prototype` |
| Decision needs a human stakeholder's input | `/to-questionnaire` |
| Something is broken / behaving wrong | `/systematic-debugging` |
| Merge conflict in progress | `/resolving-merge-conflicts` |
| Manual provisioning steps (infra, secrets) | `/wizard` |
| Message didn't land, need to re-pitch | `/wait-what` |
