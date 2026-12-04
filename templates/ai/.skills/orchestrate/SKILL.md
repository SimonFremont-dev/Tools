---
name: orchestrate
description: Orchestrate a whole project or feature from specification to a ready PR by running each step skill in order. Includes automatic project setup via setup-project skill. Supports both project-level and feature-level workflows.
input: user requirements (interactive) or existing spec files
output: docs/pr.md or docs/features/<feature>-pr.md
---

# Orchestrate a Project or Feature

Run the step skills in order for either **project setup** or **feature development**.
Each step reads its input file and writes its output markdown file; the output
of one step is the input of the next, creating a fully file-driven chain under `docs/`.

## Project-Level Workflow (New Projects)

For creating a new project from scratch:

| # | Step | Skill | Input | Output | Purpose |
|---|------|-------|-------|--------|---------|
| 1 | Global project spec | `project-spec` | user answers | `docs/project-spec.md` | Define global context (lang, db, framework) |
| 2 | Project setup | `setup-project` | `docs/project-spec.md` | `docs/setup.md` | Scaffold project structure |
| 3 | Technical design | `design` | `docs/project-spec.md`, `docs/setup.md` | `docs/design.md` | Overall architecture |
| 4 | Task plan | `plan` | `docs/design.md` | `docs/plan.md` | Implementation tasks |
| 5 | Implementation (TDD) | `implement` | `docs/plan.md` | `docs/implementation.md` | Write code |
| 6 | Tests + quality gates | `verify` | `docs/implementation.md` | `docs/verification.md` | Validate everything |
| 7 | Conventional commit | `commit` | `docs/verification.md` | `docs/commits.md` | Commit changes |
| 8 | Pull request | `pr` | `docs/commits.md` | `docs/pr.md` | Open PR |

**Key insight**: `docs/project-spec.md` is created once and serves as **global
context** for all subsequent work, including feature development.

## Feature-Level Workflow (Existing Projects)

For adding features to an existing project (where `docs/project-spec.md` already exists):

| # | Step | Skill | Input | Output | Purpose |
|---|------|-------|-------|--------|---------|
| 1 | Feature spec | `feature-spec` | user answers, `docs/project-spec.md` | `docs/features/<feature>-spec.md` | Define feature requirements |
| 2 | Technical design | `design` | `docs/project-spec.md`, `docs/features/<feature>-spec.md` | `docs/features/<feature>-design.md` | Feature architecture |
| 3 | Task plan | `plan` | `docs/features/<feature>-design.md` | `docs/features/<feature>-plan.md` | Feature tasks |
| 4 | Implementation (TDD) | `implement` | `docs/features/<feature>-plan.md` | `docs/features/<feature>-implementation.md` | Write feature code |
| 5 | Tests + quality gates | `verify` | `docs/features/<feature>-implementation.md` | `docs/features/<feature>-verification.md` | Validate feature |
| 6 | Conventional commit | `commit` | `docs/features/<feature>-verification.md` | append to `docs/commits.md` | Commit feature |
| 7 | Pull request | `pr` | `docs/commits.md` | `docs/features/<feature>-pr.md` or main PR | Open feature PR |

**Key insight**: Each feature spec **references** `docs/project-spec.md` for global
context (language, database, conventions), ensuring consistency across all features.

## Rules (Both Workflows)

- Run steps strictly in order; do not start a step whose input file is
  missing or stale — finish (or re-run) the previous step first.
- Steps are always sequential; concurrency applies only *within* the
  `implement` step, across independent tasks (see below).
- If the user already has a spec file (project or feature), start from that
  step instead of step 1.
- **Project spec is always available**: `docs/project-spec.md` provides global
  context that all steps can reference.
- Practice skills (`tdd`, `clean-code`, `clean-architecture`), tool skills
  (`sql-migrations`, `git-conventions`) and the always-on `.rules/` /
  `.hooks/` are applied *within* the steps, not as separate pipeline stages.
- After each step, summarize for the user: what was written and where.
- If a step fails (e.g. gates not green in `verify`), fix and re-run that
  step and the following ones — never skip ahead.

## Running independent tasks concurrently (multiplexer set)

`docs/plan.md` (or feature plan files) mark each in-scope task as `parallel`
(with the tasks it may run alongside) or `sequential`. Run each batch of
parallel tasks concurrently in a terminal multiplexer session set —
**default: `tmux`** (set `MUX=zellij` or `MUX=screen` to switch).

- For each task in the batch, open a dedicated window in a session named
  after the project, e.g.:
  `tmux new-session -d -s <project> -n <task>` (first task) then
  `tmux new-window -t <project> -n <task>` for the others, and drive each
  with `tmux send-keys -t <project>:<task> '<agent command for the task>' Enter`.
- Wait for the whole batch: poll each window with
  `tmux capture-pane -t <project>:<task> -p` and read the result; a task is
  done when its agent reports completion or its output file exists.
- Collect and merge the batch results (code, implementation.md entries),
  resolve any conflict between tasks that touched the same area, then proceed
  to the next batch. Kill the session when done (`tmux kill-session -t <project>`)
  or reuse it for the next batch.
- Never run tasks concurrently when they touch the same files or when one
  task's output is another's input — those stay `sequential` in the plan.

## Quick Reference

### For a new project:
```
Use orchestrate → project-spec → setup-project → design → plan → implement → verify → commit → pr
```
Creates `docs/project-spec.md` once, which all future features will reference.

### For a new feature in existing project:
```
Use orchestrate → feature-spec → design → plan → implement → verify → commit → pr
```
Each feature spec references the existing `docs/project-spec.md`.

### Key files:
- `docs/project-spec.md` - Global, created once, referenced by all
- `docs/setup.md` - Project structure info
- `docs/features/<feature>-spec.md` - Feature-specific requirements
- `docs/features/<feature>-design.md` - Feature architecture
- All other files follow the same pattern per feature

## Important: Project Spec is Always Available

The `docs/project-spec.md` file is the **single source of truth** for:
- Language and framework conventions
- Database configuration
- Quality gates and testing requirements
- Deployment constraints
- Practice skills to follow

All feature specifications and designs **must reference** this file to ensure
consistency across the entire project.
