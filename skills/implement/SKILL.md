---
name: implement
description: Implement the planned tasks with TDD and record what was built. Step 5 of the project flow / step 4 of the feature flow (orchestrated by the `tools:orchestrate` skill). Reads the numbered task files from the plan step's `tasks/` folder.
input: docs/tasks/ (project) or docs/features/<feature>/tasks/ (feature) — or a single numbered task file
output: docs/005-implementation.md (project) or docs/features/<feature>/004-implementation.md (feature)
---

# Implement

Read the numbered task files in the input `tasks/` folder in numerical order
(`001-*.md`, `002-*.md`, ...) — or a single task file if one is given — and
implement the in-scope tasks following the `tools:tdd` skill (red → green → refactor)
and the `tools:clean-code` / `tools:clean-architecture` practice skills.

## Rights granted while running this skill

Skill-level rights — rights not listed here are **not** granted:

| Path | Read | Write | Execute |
|---|---|---|---|
| `docs/tasks/` (project) or `docs/features/<feature>/tasks/` (feature) — the numbered task files | yes | no | no |
| spec/design files (`docs/001-project-spec.md`, `docs/003-design.md` or `docs/features/<feature>/002-design.md`) | yes | no | no |
| `docs/005-implementation.md` or `docs/features/<feature>/004-implementation.md` | yes | yes — create/overwrite this one file only | no |
| `docs/adr/` | yes | yes — ADR file only, if an architectural deviation needs one | no |

### Per-task rights

Each numbered task file (`NNN-*.md`, written by the `tools:plan` skill) carries its
own **rights block**: the exact files and folders the task may touch
(read/write) and the commands it may execute. While executing task `NNN`, the
agent is granted **only** the rights declared in that task's block:

- **write**: exactly the files/folders listed in task `NNN`'s rights block
  (source files, tests, migrations) — never files owned by another task;
- **read**: the whole project tree, for context;
- **execute**: only the commands listed in task `NNN`'s block, typically
  `make test` (plus `make db-new` when the task adds a migration).

Tasks marked `parallel` must declare disjoint write sets. If two parallel tasks
list the same file, the lower-numbered task wins and the conflict is recorded
in the implementation file. A task's rights never extend beyond its own block.

Then write the implementation file (`docs/005-implementation.md` for project-level,
`docs/features/<feature>/004-implementation.md` for feature-level):

- tasks done vs. skipped (and why),
- files created/changed and what each is for,
- deviations from the task files / the design file (with an ADR in
  `docs/adr/` if the deviation is architectural),
- migrations added (`make db-new`), if any.

Do not mark a task done until its tests pass locally (`make test`).
