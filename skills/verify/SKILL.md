---
name: verify
description: Run the tests and every enforced quality gate, and record the results. Step 5 of the project flow (orchestrated by the `tools:orchestrate` skill).
input: docs/005-implementation.md or docs/features/<feature>/004-implementation.md
output: docs/006-verification.md or docs/features/<feature>/005-verification.md
---

# Verify

Read the input implementation file (`docs/005-implementation.md` or
`docs/features/<feature>/004-implementation.md`), then run the full local gate
set and write the verification file (`docs/006-verification.md` or
`docs/features/<feature>/005-verification.md`) with the results.

## Rights granted while running this skill

Rights not listed here are **not** granted.

| Path | Read | Write | Execute |
|---|---|---|---|
| implementation input file (`docs/005-implementation.md` or `docs/features/<feature>/004-implementation.md`) | yes | no | no |
| whole project source tree | yes | yes — only to fix failing gates | no |
| verification output file (`docs/006-verification.md` or `docs/features/<feature>/005-verification.md`) | yes | yes — create/overwrite this one file only | no |

Executable commands (execute rights): `make fmt`, `make fmt-check`, `make lint`,
`make lint-report`, `make security`, `make test`, `make build`, and
`make db-lint` when migrations were added.

## Commands (see `tools:rules-ci-gates` for the CI equivalents)

- `make fmt` then `make fmt-check`
- `make lint` (and `make lint-report` for the severity health summary)
- `make security`
- `make test`
- `make build`
- `make db-lint` if migrations were added (see `tools:rules-db-lint`)

## What goes in the verification file

A table: gate → command → result (pass/fail) → notes. If anything fails, fix
the code and re-run; a step is only complete when every gate is green. End
with an explicit "all gates green: yes/no" line — the next step (`tools:commit`)
requires yes.
