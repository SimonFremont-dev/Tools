---
name: plan
description: Break the design into an ordered, testable task list. Step 3 of the project flow (orchestrated by the `orchestrate` skill). Creates individual task files in a tasks/ folder.
input: docs/03-design.md (project) or docs/features/<feature>/02-design.md (feature)
output: docs/features/<feature>/tasks/01-*.md, 02-*.md, ... (feature) or docs/tasks/01-*.md, 02-*.md, ... (project)
---

# Plan

Read the input design file and create individual task files in a `tasks/` folder.

## Output Structure

For **project-level** planning (input: `docs/03-design.md`):
- Creates `docs/tasks/` directory
- Each task gets its own file: `docs/tasks/01-<task-name>.md`, `docs/tasks/02-<task-name>.md`, etc.

For **feature-level** planning (input: `docs/features/<feature>/02-design.md`):
- Creates `docs/features/<feature>/tasks/` directory
- Each task gets its own file: `docs/features/<feature>/tasks/01-<task-name>.md`, etc.

## What Goes in Each Task File

Each numbered task file (e.g., `01-<task-name>.md`) contains:

- **Task number and name** in the filename (e.g., `01-create-user-model.md`)
- **Content of the file**:
  ```markdown
  # Task 01: <Task Description>
  
  ## Description
  One-line description of what this task accomplishes.
  
  ## Files to Touch
  - List of files this task will create or modify
  
  ## Testing Strategy
  How this task will be tested (behavior to cover, per the `tdd` skill):
  - Test case 1
  - Test case 2
  
  ## Dependencies
  - Other tasks this depends on (by number)
  
  ## Concurrency
  - `parallel`: Can run alongside tasks [list task numbers]
  - `sequential`: Must run after dependencies complete
  
  ## In Scope
  - yes/no: Whether this task is in scope for the current iteration
  ```

## Task Creation Rules

1. **Numbering**: Tasks are numbered sequentially starting from 01
2. **Naming**: Use kebab-case for filenames (e.g., `01-create-user-model.md`)
3. **Order**: Order tasks so each one leaves the project buildable and tests green
   - Small vertical slices first
   - Infrastructure/wiring last
4. **Concurrency Markers**: Each task must have a concurrency marker:
   - `parallel` (list the tasks it may run alongside)
   - `sequential` (when it depends on another task's output or touches same files)

## Example Output Structure

For a feature named "user-authentication":
```
docs/features/user-authentication/
├── 01-spec.md
├── 02-design.md
└── tasks/
    ├── 01-create-user-model.md
    ├── 02-implement-auth-service.md
    ├── 03-add-middleware.md
    └── 04-write-integration-tests.md
```

## Implementation Skill Integration

The `implement` skill can accept:
- The entire `tasks/` folder path: `docs/features/<feature>/tasks/`
- A specific task file: `docs/features/<feature>/tasks/01-create-user-model.md`

When passed a folder, the implement skill will process all task files in order.
When passed a specific file, it will implement only that task.

## Processing Flow

1. Read the input design file
2. Identify all tasks from the design
3. Create the `tasks/` directory if it doesn't exist
4. For each task:
   - Create a numbered markdown file
   - Write the task details with all required sections
5. Return the path to the tasks folder or the list of created files
