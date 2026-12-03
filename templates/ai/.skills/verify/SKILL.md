---
name: verify
description: Run the tests and every enforced quality gate, and record the results. Step 5 of the project flow (orchestrated by the `orchestrate` skill).
input: docs/implementation.md
output: docs/verification.md
---

# Verify

Read the input `docs/implementation.md`, then run the full local gate set and
write `docs/verification.md` with the results.

## Commands (see `.hooks/ci-gates.md` for the CI equivalents)

- `make fmt` then `make fmt-check`
- `make lint` (and `make lint-report` for the severity health summary)
- `make security`
- `make test`
- `make build`
- `make db-lint` if migrations were added (see `.hooks/db-lint.md`)

## What goes in docs/verification.md

A table: gate → command → result (pass/fail) → notes. If anything fails, fix
the code and re-run; a step is only complete when every gate is green. End
with an explicit "all gates green: yes/no" line — the next step (`commit`)
requires yes.
