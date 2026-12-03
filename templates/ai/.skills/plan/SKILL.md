---
name: plan
description: Break the design into an ordered, testable task list. Step 3 of the project flow (orchestrated by the `orchestrate` skill).
input: docs/design.md
output: docs/plan.md
---

# Plan

Read the input `docs/design.md` and write `docs/plan.md`.

## What goes in docs/plan.md

An ordered checklist of tasks, each with:

- a one-line description,
- the files it is expected to touch,
- how it will be tested (the behavior to cover, per the `tdd` skill),
- dependencies on earlier tasks,
- a concurrency marker: `parallel` (list the tasks it may run alongside) or
  `sequential` — a task is `sequential` when it depends on another task's
  output or touches the same files as a concurrent task. The `orchestrate`
  skill runs `parallel` batches concurrently in a multiplexer (tmux by
  default).

Order tasks so each one leaves the project buildable and tests green
(small vertical slices first, infrastructure/wiring last). Mark the tasks
that are in scope for the current iteration vs. later.
