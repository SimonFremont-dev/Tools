# AGENTS.md — agent instructions for {{PROJECT}}

This project was scaffolded from the Tools library
(https://github.com/SimonFremont-dev/Tools). Keep it that way.

## Conventions

- Language: {{LANG}}. Layout, lint config, Makefile targets and pipeline come
  from the Tools templates — do not invent parallel conventions.
- All commands go through the Makefile: `make setup run test lint fmt-check
  security build docker-build k8s-deploy lint-report` (see `make help`-style
  targets in the Makefile; per-language commands in `Makefile.lang`).
- CI/CD: see `PIPELINE.md`. The merge gates are the jobs of
  `.github/workflows/ci.yml`; never weaken them.
- Templates and placeholder rules: `docs/conventions.md` in the Tools repo.

## Changing the project setup with an agent

- Hooks live in `.hooks/` — AI agent hooks (`hooks.json`): `notify.sh` plays a
  ding from `.hooks/sounds/` (e.g. `ding.wav`) on Notification/Stop, i.e. when
  the agent is waiting for an instruction or an answer to continue.
  `tools new` / `tools apply` register `hooks.json` into `.claude/settings.json`.
- Rules live in `.rules/` — always-on conventions and good practices: the
  enforced quality gates (pre-commit, pre-push, CI gates, db-lint) plus the
  language conventions for `{{LANG}}` (if present).
- Skills live in `.skills/` — this project's skill set:
  - `orchestrate` — run the whole project OR feature flow (see workflows below)
  - step skills: `project-spec`, `setup-project`, `feature-spec`, `design`, `plan`,
    `implement`, `verify`, `commit`, `pr`
    - **`project-spec`** — creates `docs/project-spec.md` (GLOBAL, one per project)
    - **`setup-project`** — automatically executes `tools new`/`tools apply` from project spec
    - **`feature-spec`** — creates `docs/features/<feature>-spec.md` (references project-spec)
  - `tdd`, `clean-code`, `clean-architecture` — practice skills (linkable to any
    project; prune the ones this project does not follow)
  - `sql-migrations` (Atlas: migrations/ + atlas.sum, atlas.hcl) and
    `git-conventions` (conventional commits + conventional branch names)
- Re-apply a stage: `tools apply <stage> --lang {{LANG}} --dir . [--force]`
  (build the CLI from the Tools repo: `go build -o bin/tools ./cmd/tools`).

## Project and Feature Specifications

### Global Project Specification (`docs/project-spec.md`)

- Created **once** per project using the `project-spec` skill
- Contains: project name, module path, language, framework, database, stages, conventions
- **Always available** as context for all features
- **Read-only** for feature development (only updated for project-wide changes)

### Feature Specifications (`docs/features/<feature>-spec.md`)

- Created **per feature** using the `feature-spec` skill
- Contains: feature name, description, user stories, acceptance criteria, technical requirements
- **References** `docs/project-spec.md` for global context
- Allows features to be developed independently while following project conventions

## Workflows

### Project Setup Flow (run once)
```
1. project-spec     → docs/project-spec.md   (global context)
2. setup-project    → docs/setup.md           (scaffold project)
3. design           → docs/design.md         (overall architecture)
4. plan             → docs/plan.md           (initial tasks)
5. implement        → docs/implementation.md
6. verify           → docs/verification.md
7. commit           → docs/commits.md
8. pr               → docs/pr.md
```

Use `orchestrate` skill to run this entire flow automatically.

### Feature Development Flow (run per feature)
```
1. feature-spec     → docs/features/<feature>-spec.md     (feature requirements)
2. design           → docs/features/<feature>-design.md    (feature architecture)
3. plan             → docs/features/<feature>-plan.md      (feature tasks)
4. implement        → docs/features/<feature>-implementation.md
5. verify           → docs/features/<feature>-verification.md
6. commit           → append to docs/commits.md
7. pr               → docs/features/<feature>-pr.md
```

Use `orchestrate` skill to run this flow, which will automatically detect
existing `docs/project-spec.md` and use it for context.

### Important: The Project Spec is the Single Source of Truth

All feature specifications **must reference** `docs/project-spec.md` for:
- Language and framework conventions
- Database configuration
- Quality gates and testing requirements  
- Deployment constraints
- Practice skills to follow

This ensures consistency across all features in the project.
