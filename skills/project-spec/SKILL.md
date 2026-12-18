---
name: project-spec
description: Interactively define the global project specification including git settings. Creates docs/001-project-spec.md which serves as context for all feature specifications. Step 1 of the project setup flow (before setup-project).
input: user answers (interactive)
output: docs/001-project-spec.md
---

# Project Specification

This skill creates the **global project specification** that serves as context for
all feature specifications and development work. The project spec is created once
per project and remains available throughout the project's lifetime.

## Rights granted while running this skill

Rights not listed here are **not** granted. This skill only asks questions and
writes one file; it runs no commands.

| Path | Read | Write | Execute |
|---|---|---|---|
| `docs/001-project-spec.md` | yes (read-only once written) | yes — create/overwrite this one file only | no |
| project tree (`go.mod`, `package.json`, `pyproject.toml`, `Dockerfile`, `docker-compose.yml`, `.github/workflows/`, `deployments/`, `Makefile`, …) plus this plugin's components (`skills/`, `ai.mistral.vibe/`) | yes — for the conventions-coverage audit in step 6 | no | no |
| Tools repo `templates/` tree (coverage audit in step 6) | yes | no | no |

Executable commands: none.

## When to use

- When starting a new project
- When the project spec doesn't exist yet
- Before using `tools:setup-project` to scaffold the project
- Before creating any feature specifications

## Workflow

### 1. Ask the questions

Ask the user, batching related questions together:

- **Project name**: Short identifier for the project
- **Module/import path** (e.g. `github.com/me/myapp`)?
- **Language**: `go` | `node` | `python` | `react`?
- **Framework and main libraries** (e.g. gorilla/mux, express, fastapi)?
- **Database(s)**: `postgres`, `mysql`, `sqlite`, `none`, or comma-separated for
  several (e.g. `postgres,mysql`)? Drives the `--db` flag, one `atlas.<db>.hcl`
  per engine and the `.env.<db>.example` credential templates
- **Other data stores and infrastructure dependencies** (redis, kafka, ...)?
- **CI/CD provider**: `github-actions` (default) | `gitlab-ci` | other?
- **Deployment target**: `none` | `docker-compose` | `kubernetes`?
- **Which stages to (re)apply**: `dev`, `quality`, `build`, `cicd`, `kubernetes`, `ai`, `docs`, `database`
- **Which practice skills should this project enforce** (the linkable skill set)?
  Available: `tools:tdd`, `tools:clean-code`, `tools:clean-architecture`. Language conventions are
  not skills: they live as always-on knowledge shipped by this plugin (e.g. `tools:rules-go-conventions`).
- **Git enabled**: `yes` or `no` - If yes, the project will use git for version control,
  and features will create branches and PRs automatically.

Record the answers as the **global project spec** in `docs/001-project-spec.md` (a
structured markdown summary that can be referenced by all features).

### 2. Format for docs/001-project-spec.md

Write the spec in a structured format that other skills can parse:

```markdown
# Project Specification

## Overview
Brief description of the project purpose and scope.

## Technical Details

- **Project name**: `myapp`
- **Module/Import Path**: `github.com/me/myapp`
- **Language**: `go`
- **Framework**: `gorilla/mux, zap`
- **Database(s)**: `postgres,mysql`
- **Other Dependencies**: `redis`
- **CI/CD Provider**: `github-actions`
- **Deployment Target**: `kubernetes`

## Project Setup

- **Stages to apply**: `dev,quality,build,cicd,kubernetes,ai,docs,database`
- **Initialize Git**: `yes`
- **Git Enabled**: `yes`
- **Main Branch**: `main`

## Git Workflow (if Git Enabled = yes)

- **Branch naming**: conventional commits (e.g., `feat/<feature>`, `fix/<issue>`)
- **Pull request target**: `main`
- **Commit message format**: conventional commits
- **Features create branches**: `yes` - Each feature creates its own branch
- **PR review required**: `yes` - All PRs must be reviewed before merging

## Conventions

All features in this project must follow:
- Language conventions from `tools:rules-<language>-conventions`
- Practice skills: tdd, clean-code, clean-architecture
- Quality gates from `tools:rules-ci-gates`
- Git conventions from `tools:rules-git-conventions` (if Git Enabled = yes)

## Notes
Any additional context or constraints that apply to all features.
```

### 3. This file is the single source of truth

The `docs/001-project-spec.md` file:
- Is created **once** per project
- Is **read-only** for most operations (only updated when project-wide changes occur)
- Serves as **context** for all feature specifications
- Is referenced by `tools:setup-project`, `tools:feature-spec`, `tools:design`, and other skills
- Contains **git settings** that determine if features create branches and PRs

### 4. Pass to setup-project

After writing `docs/001-project-spec.md`, the next step is `tools:setup-project`, which will:
- Parse the project spec file to extract project parameters
- If `Git Enabled = yes`, pass `--git` flag to `tools new` to initialize git
- Ask for any missing information
- Execute `tools new` or `tools apply` automatically
- Write `docs/002-setup.md` with the results

Do not manually run `tools new` or `tools apply` — the `tools:setup-project` skill
handles this automatically.

### 5. Feature Development with Git

Once the project is set up and git is enabled:

1. **feature-spec** checks `docs/001-project-spec.md` for git settings
2. If `Git Enabled = yes`, feature-spec:
   - Creates a new branch: `feat/<feature-name>` (or `fix/<feature-name>` for bug fixes)
   - Switches to that branch
   - All subsequent commits go to this branch
3. **commit** skill commits changes to the current (feature) branch
4. **pr** skill creates a PR from the feature branch to `main`
5. PR must be **reviewed and approved** before merging

This ensures that:
- All feature development happens in isolated branches
- Main branch always remains stable
- All changes can be reviewed before merging
- Git history remains clean and organized

To run the whole **project** flow (spec -> setup -> design -> plan -> implement ->
verify -> commit -> pr), use the `tools:orchestrate` skill.

To run a **feature** flow, use the feature-oriented orchestrate flow (see feature-spec skill).

## 6. Audit conventions coverage — ALERT on gaps

List every tool/technology now present in the project, detected from:
`go.mod` / `package.json` / `pyproject.toml`, `Dockerfile`, `docker-compose.yml`,
`.github/workflows/`, `deployments/`, `Makefile` targets, plus the `tools:*` skills,
agents, hooks and knowledge shipped by this plugin,
plus the answers from step 1 (frameworks, databases).

Check each against the Tools repo `templates/` tree:
`bootstrap/<lang>/`, `<stage>/` (dev, quality, build, cicd, kubernetes, ai, docs)
and their `<lang>` overlays.

For every tool WITHOUT a matching template or config, print an explicit alert:

```
⚠ no conventions in Tools for: <tool> (<why it matters>)
  → search good practices for <tool> and add a template under
    templates/<stage>/[<lang>/] in the Tools repo so future projects get it
```

Collect all alerts in a final "Coverage alerts" section of your answer.
