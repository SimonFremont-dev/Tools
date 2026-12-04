---
name: design
description: Turn the project spec into a technical design — architecture, data model, API surface, ADRs. Step 2 of the project flow (orchestrated by the `orchestrate` skill).
input: docs/spec.md
output: docs/design.md
---

# Design

Read the input `docs/spec.md` and write `docs/design.md`.

## What goes in docs/design.md

- **Architecture**: layers and module/package layout following the
  `clean-architecture` skill and the language rules in `.rules/`; record
  significant decisions as ADRs in `docs/adr/`.
- **Data model**: entities and their relations; if a database is involved,
  the initial schema and the migration plan (see `sql-migrations` skill:
  `migrations/` + `atlas.sum`, one logical change per migration).
- **API surface**: endpoints/operations, request/response shapes, error model.
- **External dependencies**: what is called, timeouts, failure modes.
- **Open questions**: anything the spec leaves ambiguous, with the chosen
  default and how to revisit it.

Keep it short and decision-oriented: the goal is that `docs/plan.md` can be
written from this file alone.
