---
name: implement
description: Implement the planned tasks with TDD and record what was built. Step 4 of the project flow (orchestrated by the `orchestrate` skill).
input: docs/plan.md
output: docs/implementation.md
---

# Implement

Read the input `docs/plan.md` and implement its in-scope tasks following the
`tdd` skill (red → green → refactor) and the `clean-code` /
`clean-architecture` practice skills.

Then write `docs/implementation.md`:

- tasks done vs. skipped (and why),
- files created/changed and what each is for,
- deviations from `docs/plan.md` / `docs/design.md` (with an ADR in
  `docs/adr/` if the deviation is architectural),
- migrations added (`make db-new`), if any.

Do not mark a task done until its tests pass locally (`make test`).
