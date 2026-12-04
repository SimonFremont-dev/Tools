---
name: setup-project
description: Scaffold a new project or update an existing one from the project spec and design, executing the Tools CLI commands automatically. Step 2 of the project flow (after project-spec, before design), orchestrated by the orchestrate skill.
input: docs/spec.md (required), docs/design.md (optional)
output: docs/setup.md
---

# Setup Project

This skill automates project scaffolding using the Tools CLI, eliminating the need to manually run `tools new` or `tools apply` commands.

## When to use

- After `project-spec` has created `docs/spec.md` with the project requirements
- When you want to bootstrap a new project from scratch
- When you want to add stages to an existing project

## Workflow

### For new projects (no existing project directory)

1. **Read** `docs/spec.md` to extract project parameters
2. **Ask** the user to confirm or provide missing parameters:
   - Project name
   - Module/import path
   - Language (go, node, python, react)
   - Database(s) (postgres, mysql, sqlite, or comma-separated)
   - Stages to include (dev, quality, build, cicd, kubernetes, ai, docs, database)
   - Whether to initialize git (`--git` flag)
3. **Build** the Tools CLI if not already built: `go build -o bin/tools ./cmd/tools`
4. **Execute**: `bin/tools new <name> --lang <lang> --module <module> --db <db> --stages <stages> [--git]`
5. **Write** `docs/setup.md` with:
   - The executed command
   - The created directory
   - List of applied stages
   - Any warnings or errors

### For existing projects (project directory exists)

1. **Detect** existing project in current directory
2. **Read** `docs/spec.md` and `docs/design.md` (if exists)
3. **Ask** user which stages to add/update
4. **Execute**: `bin/tools apply <stage> --lang <lang> --db <db> --dir . [--force]` for each stage
5. **Write** `docs/setup.md` with applied changes

## Project Parameters Extraction

Parse `docs/spec.md` to extract these key-value pairs:

```markdown
## Project Specification

- **Project name**: `myapp`
- **Module/Import Path**: `github.com/me/myapp`
- **Language**: `go`
- **Framework**: `gorilla/mux`
- **Database(s)**: `postgres,mysql`
- **CI/CD Provider**: `github-actions`
- **Deployment Target**: `kubernetes`
- **Stages**: `dev,quality,build,cicd,kubernetes,ai,docs,database`
- **Practice Skills**: `tdd,clean-code,clean-architecture`
```

If the information is not in a parseable format, or if `docs/spec.md` doesn't exist, **ask the user interactively** for each parameter.

## Output: docs/setup.md

Write a markdown file with:

```markdown
# Project Setup

## Command Executed
```
bin/tools new myapp --lang go --module github.com/me/myapp --db postgres,mysql --stages dev,quality,build,cicd,kubernetes,ai,docs,database --git
```

## Result
- Created: `/path/to/myapp`
- Stages applied: dev, quality, build, cicd, kubernetes, ai, docs, database
- Git initialized: yes

## Next Steps
Proceed to [design](design) step to create the technical design.
```

## Integration with orchestrate

When used within the `orchestrate` skill flow:
1. `project-spec` -> creates `docs/spec.md`
2. **`setup-project`** -> reads `docs/spec.md`, executes tools, creates `docs/setup.md`
3. `design` -> reads `docs/spec.md` and `docs/setup.md`, creates `docs/design.md`
4. Continue with plan, implement, verify, commit, pr

## Important Notes

- Requires the Tools repo to be available locally (either as a dependency or checked out)
- The `tools` binary must be built before execution
- If `docs/spec.md` is missing or incomplete, prompt the user for required parameters
- For existing projects, use `tools apply` to add individual stages
- Always check for errors and report them clearly to the user
