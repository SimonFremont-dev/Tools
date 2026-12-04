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
  - `orchestrate` — run the whole project flow (spec → **setup** → design → plan →
    implement → verify → commit → pr), each step reading the previous step's
    markdown output under `docs/`
  - step skills: `project-spec`, **`setup-project`**, `design`, `plan`, `implement`,
    `verify`, `commit`, `pr` (normally driven by `orchestrate`, not called directly)
    - **`setup-project`** automatically executes `tools new` or `tools apply` to
      scaffold the project from `docs/spec.md` — no manual CLI commands needed
  - `tdd`, `clean-code`, `clean-architecture` — practice skills (linkable to any
    project; prune the ones this project does not follow)
  - `sql-migrations` (Atlas: migrations/ + atlas.sum, atlas.hcl) and
    `git-conventions` (conventional commits + conventional branch names)
- Re-apply a stage: `tools apply <stage> --lang {{LANG}} --dir . [--force]`
  (build the CLI from the Tools repo: `go build -o bin/tools ./cmd/tools`).

## Project Creation Workflow

For new projects, use the `orchestrate` skill which now includes automatic setup:
1. **project-spec**: Ask functional specification questions, write `docs/spec.md`
2. **setup-project**: Parse spec, execute `tools new` automatically, write `docs/setup.md`
3. **design**: Create technical design, write `docs/design.md`
4. Continue with plan, implement, verify, commit, pr

The `setup-project` skill eliminates the need to manually run `tools new` or
`tools apply` — it handles all scaffolding automatically based on the project spec.
