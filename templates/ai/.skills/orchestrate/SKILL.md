---
name: orchestrate
description: Orchestrate a whole project from functional specification to a ready PR by running each step skill in order, feeding each step's output file as the next step's input.
input: user requirements (interactive) or an existing docs/spec.md
output: docs/pr.md
---

# Orchestrate a project

Run the step skills in order. Each step reads its input file and writes its
output markdown file; the output of one step is the input of the next, so the
chain is fully driven by files under `docs/`.

| # | Step | Skill (`.skills/`) | Input | Output |
|---|------|--------------------|-------|--------|
| 1 | Functional specification | `project-spec` | user answers (interactive) | `docs/spec.md` |
| 2 | Technical design | `design` | `docs/spec.md` | `docs/design.md` |
| 3 | Task plan | `plan` | `docs/design.md` | `docs/plan.md` |
| 4 | Implementation (TDD) | `implement` | `docs/plan.md` | `docs/implementation.md` |
| 5 | Tests + quality gates | `verify` | `docs/implementation.md` | `docs/verification.md` |
| 6 | Conventional commit | `commit` | `docs/verification.md` | `docs/commits.md` |
| 7 | Pull request | `pr` | `docs/commits.md` | `docs/pr.md` |

## Rules

- Run steps strictly in order; do not start a step whose input file is
  missing or stale — finish (or re-run) the previous step first.
- If the user already has a `docs/spec.md` (or later file), start from that
  step instead of step 1.
- Practice skills (`tdd`, `clean-code`, `clean-architecture`), tool skills
  (`sql-migrations`, `git-conventions`) and the always-on `.rules/` /
  `.hooks/` are applied *within* the steps, not as separate pipeline stages.
- After each step, summarize for the user: what was written and where.
- If a step fails (e.g. gates not green in `verify`), fix and re-run that
  step and the following ones — never skip ahead.
