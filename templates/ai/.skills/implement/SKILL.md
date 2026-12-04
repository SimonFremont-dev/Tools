---
name: implement
description: Implement the planned tasks with TDD and record what was built. Step 4 of the project flow (orchestrated by the `orchestrate` skill). Accepts either a tasks folder or a specific task file.
input: docs/tasks/ (project) or docs/features/<feature>/tasks/ (feature) or a specific task file
output: docs/05-implementation.md (project) or docs/features/<feature>/04-implementation.md (feature)
---

# Implement

Read the input tasks and implement them following the `tdd` skill (red → green → refactor) 
and the `clean-code` / `clean-architecture` practice skills.

## Input Options

The `implement` skill can accept one of the following:

1. **A tasks folder path**: `docs/features/<feature>/tasks/` or `docs/tasks/`
   - Processes all task files in the folder in numerical order
   - Each task file (e.g., `01-create-user-model.md`, `02-implement-auth-service.md`) is implemented sequentially

2. **A specific task file**: `docs/features/<feature>/tasks/01-create-user-model.md`
   - Implements only that specific task

## Processing Flow

### When given a folder:
1. List all files in the tasks folder in numerical order (by filename)
2. For each task file:
   - Read the task details
   - Implement the task following TDD:
     - Write failing tests first (red)
     - Implement the code to make tests pass (green)
     - Refactor while keeping tests green
   - Verify tests pass locally (`make test`)
3. Write the implementation summary

### When given a specific file:
1. Read the specific task file
2. Implement that task following TDD:
   - Write failing tests first (red)
   - Implement the code to make tests pass (green)
   - Refactor while keeping tests green
3. Verify tests pass locally (`make test`)
4. Write the implementation summary

## Output

Write the output to:
- For project-level: `docs/05-implementation.md`
- For feature-level: `docs/features/<feature>/04-implementation.md`

The implementation markdown file contains:
- tasks done vs. skipped (and why),
- files created/changed and what each is for,
- deviations from the task file(s) / `docs/design.md` (with an ADR in `docs/adr/` if the deviation is architectural),
- migrations added (`make db-new`), if any.

## Rules

- Do not mark a task done until its tests pass locally (`make test`)
- Follow the `tdd` skill workflow: red → green → refactor
- Follow the `clean-code` and `clean-architecture` practice skills
- If implementing from a folder, process tasks in numerical order
- If a task depends on another, ensure dependencies are implemented first

## Concurrency Support

When processing tasks from a folder:
- Respect the concurrency markers from each task file
- `parallel` tasks can be run concurrently (using tmux/screen as per orchestrate skill)
- `sequential` tasks must be completed before dependent tasks start
