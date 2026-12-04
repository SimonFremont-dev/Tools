---
name: project-spec
description: Interactively define or update a project's spec by asking questions (language, framework, tools, CI/CD, deployment), then pass to setup-project to scaffold the project. Step 1 of the project flow (orchestrated by the orchestrate skill).
input: user answers (interactive)
output: docs/spec.md
---

# Project spec

## 1. Ask the questions

Ask the user, batching related questions together:

- Project name and module/import path (e.g. `github.com/me/myapp`)?
- Language: `go` | `node` | `python` | `react`?
- Framework and main libraries (e.g. gorilla/mux, express, fastapi)?
- Database(s): `postgres`, `mysql`, `sqlite`, `none`, or comma-separated for
  several (e.g. `postgres,mysql`)? Drives the `--db` flag, one `atlas.<db>.hcl`
  per engine and the `.env.<db>.example` credential templates
- Other data stores and infrastructure dependencies (redis, kafka, ...)?
- CI/CD provider: `github-actions` (default) | `gitlab-ci` | other?
- Deployment target: `none` | `docker-compose` | `kubernetes`?
- Which stages to (re)apply: `dev`, `quality`, `build`, `cicd`, `kubernetes`, `ai`, `docs`?
- Which practice skills should this project enforce (the linkable skill set)?
  Available in `.skills/`: `tdd`, `clean-code`, `clean-architecture`. Language
  conventions are not skills: they live as always-on rules in `.rules/`
  (e.g. `.rules/go-conventions.md` for `go`). Remove the SKILL.md dirs of the
  skills the project does not follow, and list the chosen ones in `AGENTS.md`.

Record the answers as the project spec in `docs/spec.md` (a short markdown
summary the user can edit later) — this file is the input of the `setup-project`
step, which will automatically scaffold the project using the Tools CLI.

To run the whole project flow (spec -> setup -> design -> plan -> implement ->
verify -> commit -> pr), use the `orchestrate` skill instead of stopping here.

## 2. Format for docs/spec.md

Write the spec in a structured format that `setup-project` can parse:

```markdown
# Project Specification

## Overview
Brief description of the project purpose.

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
- **Practice Skills**: `tdd,clean-code,clean-architecture`

## Notes
Any additional context or constraints.
```

The `setup-project` skill will parse this file to extract parameters for the
`tools new` command. Use clear, consistent formatting with bold labels.

## 3. Pass to setup-project

After writing `docs/spec.md`, the next step is `setup-project`, which will:
- Parse the spec file to extract project parameters
- Ask for any missing information
- Execute `tools new` or `tools apply` automatically
- Write `docs/setup.md` with the results

Do not manually run `tools new` or `tools apply` — the `setup-project` skill
handles this automatically.

## 4. Audit conventions coverage — ALERT on gaps

List every tool/technology now present in the project, detected from:
`go.mod` / `package.json` / `pyproject.toml`, `Dockerfile`, `docker-compose.yml`,
`.github/workflows/`, `deployments/`, `Makefile` targets, `.skills/`, `.hooks/`,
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
