---
name: orchestrate
description: Orchestrate a whole project from functional specification to a ready PR by running each step skill in order, feeding each step's output file as the next step's input. Includes automatic project setup via the setup-project skill.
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
| 2 | Project setup | `setup-project` | `docs/spec.md` | `docs/setup.md` |
| 3 | Technical design | `design` | `docs/spec.md`, `docs/setup.md` | `docs/design.md` |
| 4 | Task plan | `plan` | `docs/design.md` | `docs/plan.md` |
| 5 | Implementation (TDD) | `implement` | `docs/plan.md` | `docs/implementation.md` |
| 6 | Tests + quality gates | `verify` | `docs/implementation.md` | `docs/verification.md` |
| 7 | Conventional commit | `commit` | `docs/verification.md` | `docs/commits.md` |
| 8 | Pull request | `pr` | `docs/commits.md` | `docs/pr.md` |

## Rules

- Run steps strictly in order; do not start a step whose input file is
  missing or stale — finish (or re-run) the previous step first.
- Steps are always sequential; concurrency applies only *within* the
  `implement` step, across independent tasks (see below).
- If the user already has a `docs/spec.md` (or later file), start from that
  step instead of step 1.
- **Step 2 (setup-project)** automatically executes `tools new` or `tools apply`
  to scaffold the project based on `docs/spec.md`. No manual CLI commands needed.
- Practice skills (`tdd`, `clean-code`, `clean-architecture`), tool skills
  (`sql-migrations`, `git-conventions`) and the always-on `.rules/` /
  `.hooks/` are applied *within* the steps, not as separate pipeline stages.
- After each step, summarize for the user: what was written and where.
- If a step fails (e.g. gates not green in `verify`), fix and re-run that
  step and the following ones — never skip ahead.

## Running independent tasks concurrently (multiplexer set)

`docs/plan.md` marks each in-scope task as `parallel` (with the tasks it may
run alongside) or `sequential`. Run each batch of parallel tasks concurrently
in a terminal multiplexer session set — **default: `tmux`** (set `MUX=zellij`
or `MUX=screen` to switch).

- For each task in the batch, open a dedicated window in a session named
  after the project, e.g.:
  `tmux new-session -d -s <project> -n <task>` (first task) then
  `tmux new-window -t <project> -n <task>` for the others, and drive each
  with `tmux send-keys -t <project>:<task> '<agent command for the task>' Enter`.
- Wait for the whole batch: poll each window with
  `tmux capture-pane -t <project>:<task> -p` and read the result; a task is
  done when its agent reports completion or its output file exists.
- Collect and merge the batch results (code, `docs/implementation.md`
  entries), resolve any conflict between tasks that touched the same area,
  then proceed to the next batch. Kill the session when done
  (`tmux kill-session -t <project>`) or reuse it for the next batch.
- Never run tasks concurrently when they touch the same files or when one
  task's output is another's input — those stay `sequential` in the plan.

## Quick Start for New Projects

For a brand new project, the orchestrate skill will:
1. Ask functional specification questions (project-spec)
2. Automatically scaffold the project with Tools CLI (setup-project)
3. Guide through technical design (design)
4. Continue with planning and implementation

The `setup-project` skill handles all the template rendering and file creation
that was previously done manually with `tools new` or `tools apply`.
