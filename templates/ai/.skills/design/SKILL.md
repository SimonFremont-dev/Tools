---
name: design
description: Turn the project spec into a technical design — architecture, data model, API surface, ADRs. Step 3 of the project flow (after setup-project), orchestrated by the orchestrate skill.
input: docs/spec.md, docs/setup.md
output: docs/design.md
---

# Design

Read the input `docs/spec.md` and `docs/setup.md` and write `docs/design.md`.

The `docs/setup.md` file contains information about the project structure that
was created by the `setup-project` skill, which can inform the technical design.

## What goes in docs/design.md

- **Architecture**: layers and module/package layout following the
  `clean-architecture` skill and the language rules in `.rules/`; record
  significant decisions as ADRs in `docs/adr/`. Consider the project structure
  that was set up in `docs/setup.md`.
- **Data model**: entities and their relations; if a database is involved,
  the initial schema and the migration plan (see `sql-migrations` skill:
  `migrations/` + `atlas.sum`, one logical change per migration).
- **API surface**: endpoints/operations, request/response shapes, error model.
- **External dependencies**: what is called, timeouts, failure modes.
- **Open questions**: anything the spec leaves ambiguous, with the chosen
  default and how to revisit it.

Keep it short and decision-oriented: the goal is that `docs/plan.md` can be
written from this file alone.
