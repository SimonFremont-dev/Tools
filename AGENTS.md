# AGENTS.md — agent instructions for Tools

This repo is the Tools library (https://github.com/SimonFremont-dev/Tools)
and, at its root, the `tools` Mistral Vibe plugin (`plugin.json`, `skills/`,
`ai.mistral.vibe/`). The `templates/` tree holds only the scaffold stages;
the AI workflow (skills, step agents, hooks, rules) ships as plugin
components — see [docs/plugin.md](docs/plugin.md).

## Conventions

- Language: go. Layout, lint config, Makefile targets and pipeline come
  from the Tools templates — do not invent parallel conventions.
- All commands go through the Makefile: `make setup run test lint fmt-check
  security build docker-build k8s-deploy lint-report` (see `make help`-style
  targets in the Makefile; per-language commands in `Makefile.lang`).
- CI/CD: see `PIPELINE.md`. The merge gates are the jobs of
  `.github/workflows/ci.yml`; never weaken them.
- Templates and placeholder rules: `docs/conventions.md` in the Tools repo.

## The AI workflow comes from the `tools` plugin

This project does **not** carry its own `.vibe/skills/`, `.vibe/agents/`,
`.vibe/hooks.toml`, `.vibe/config.toml` or `.rules/` copies: they are shipped
once by the **tools plugin** (the Tools repo itself is an Agent Plugins 1.0
package — `plugin.json`, `skills/`, `ai.mistral.vibe/` at its root). Install it
user-globally, and `/reload`:

```sh
ln -s /path/to/Tools ~/.vibe/plugins/tools   # from this repo: ln -s "$(pwd)" ~/.vibe/plugins/tools
```

In this repo the plugin is the root itself, so the components live at
`skills/`, `ai.mistral.vibe/agents/`, `ai.mistral.vibe/hooks.toml` and
`ai.mistral.vibe/knowledge/` instead of a symlinked copy.

Everything is then namespaced `tools:`:

- **Skills** (`tools:<skill>`, user-invocable via `/tools:<skill>`):
  - `tools:orchestrate` — run the whole project OR feature flow (see workflows below)
  - **Step skills**:
    - `tools:project-spec` — creates `docs/001-project-spec.md` (GLOBAL, one per project, includes git settings)
    - `tools:setup-project` — automatically executes `tools new`/`tools apply` from project spec
    - `tools:feature-spec` — creates `docs/features/<feature>/001-spec.md` + **git branch + draft PR opened immediately** (if git enabled)
    - `tools:design` — creates technical design
    - `tools:plan` — creates task plan
    - `tools:implement` — implements with TDD
    - `tools:verify` — runs tests and quality gates
    - `tools:commit` — commits to **current branch** (feature branch if git enabled)
    - `tools:pr` — updates the PR from **current branch to main** and confirms **all PR checks passed** (if git enabled)
  - **Rule-based skills** (model-only): `tools:clean-architecture`, `tools:clean-code`, `tools:tdd`, `tools:git-conventions`
  - **Tool skill**: `tools:sql-migrations` (Atlas: migrations/ + atlas.sum, atlas.hcl)
- **Step agents** (`tools:<step>`, one per step skill, spawned by `tools:orchestrate`):
  see the table below. The scope guard (plugin hook `tools:scope-guard`)
  confines each step agent to its skill's read/write/execute rights block —
  in-scope work never asks you for approval.
- **Hooks** (plugin `tools:*`): `tools:ding` / `tools:stop-ding` play a sound
  when the agent waits for you or the session ends; `tools:scope-guard` enforces
  the step agents' rights; `tools:guard-env` denies reading `.env` files.
- **Rules** (plugin knowledge `tools:rules-<name>`): always-on conventions —
  `rules-ci-gates`, `rules-pre-commit`, `rules-pre-push`, `rules-db-lint`,
  `rules-clean-architecture`, `rules-clean-code`, `rules-tdd`,
  `rules-git-conventions`, `rules-<language>-conventions` (e.g. `tools:rules-go-conventions`).

Project-local remnants only: `.vibe/feature-branches/` (branch/PR tracking
files written by `tools:feature-spec`) and, optionally, a `.vibe/config.toml`
allowlist so in-scope step commands run prompt-free (a plugin cannot ship it —
copy the snippet from `docs/plugin.md` in the Tools repo; trim it to taste).

- Re-apply a stage: `tools apply <stage> --lang go --dir . [--force]`
  (build the CLI from the Tools repo: `go build -o bin/tools ./cmd/tools`).
  The `ai` stage now only renders this `AGENTS.md`.

## Step agents

Each step skill also has a dedicated plugin subagent `tools:<step>` (same name
as the skill, defined in the plugin's `ai.mistral.vibe/agents/<step>.toml`).
`tools:orchestrate` spawns these agents instead of running the steps inline:
each agent gets a fresh context with only its own skills loadable, and the
scope guard confines it to its skill's rights block.

| Agent | Skill it runs | May write | May run |
|---|---|---|---|
| `tools:project-spec` | `tools:project-spec` | `docs/001-project-spec.md` | read-only shell |
| `tools:setup-project` | `tools:setup-project` | `docs/002-setup.md` + scaffolded files | `go build`, `bin/tools`, `git init/config`, `make` |
| `tools:feature-spec` | `tools:feature-spec` | `docs/features/<feature>/`, `.vibe/feature-branches/` | branch, push, `gh pr create` |
| `tools:design` | `tools:design` | design file, `docs/adr/` | read-only shell |
| `tools:plan` | `tools:plan` | `docs/tasks/`, `docs/features/<feature>/tasks/` | read-only shell |
| `tools:implement` | `tools:implement` | the task's own rights block | `make`, `atlas` |
| `tools:verify` | `tools:verify` | verification file + gate fixes | `make` |
| `tools:help-debug` | `tools:help-debug` | debug analysis file | read-only shell |
| `tools:commit` | `tools:commit` | commits log | `git status/add/commit/push` |
| `tools:pr` | `tools:pr` | PR info file | `git push`, `gh pr`, `gh run` |

The guard denies force-push for every agent, and denies step agents any write
to the plugin's own files or another step's input files. The main session and
agents spawned without a `config_name` are not confined.

### Pinning a model per step agent (opt-in)

Agents inherit the session's model by default. To run mechanical steps on a
smaller, cheaper model, define an alias in your `[[models]]` (user
`~/.vibe/config.toml` or project `.vibe/config.toml`), then copy the agent
profile out of the plugin into your project's `.vibe/agents/<step>.toml` (plugin
files are read-only in a session) and set `active_model` (and optionally
`thinking`):

```toml
# ~/.vibe/config.toml
[[models]]
name = "your-small-model"
provider = "mistral"
alias = "tools-small"
```

```toml
# .vibe/agents/verify.toml — a regular copy of the plugin's verify.toml
active_model = "tools-small"
thinking = "low"
```

An alias Vibe cannot resolve rejects the whole agent file, so check the alias
exists first (`/model` lists them); `thinking` requires `active_model`.

## Git Workflow Settings

The project spec (`docs/001-project-spec.md`) contains **git settings** that control
the workflow:

```markdown
## Project Setup
- **Initialize Git**: yes/no
- **Git Enabled**: yes/no
- **Main Branch**: main (or custom)

## Git Workflow (if Git Enabled = yes)
- **Branch naming**: conventional commits (feat/*, fix/*, refactor/*, docs/*, chore/*)
- **Pull request target**: main (or custom)
- **Features create branches**: yes - Each feature creates its own branch
- **PR review required**: yes - All PRs must be reviewed before merging
```

**When `Git Enabled = yes`:**
- `tools:setup-project` initializes git with `--git` flag
- `tools:feature-spec` creates a new branch for each feature, pushes it, and **opens a draft PR immediately — before any work starts**
- `tools:commit` commits to the current (feature) branch and pushes, keeping the PR current
- `tools:pr` updates the existing PR and waits until **all PR checks pass** before the work is finished
- **All PRs must be reviewed and approved before merging**

**When `Git Enabled = no`:**
- No git operations are performed
- All work happens on the current branch
- No PRs are created automatically

## Rules vs Skills

- **Rules** = plugin knowledge (`tools:rules-*`) — always-on conventions,
  enforced continuously: clean-architecture, clean-code, tdd, git-conventions,
  ci-gates, pre-commit, pre-push, db-lint, and the language conventions.
- **Skills** = plugin skills (`tools:<skill>`) — process-driven steps:
  project-spec, feature-spec, design, plan, implement, verify, commit, pr,
  orchestrate, sql-migrations.

**Rule-based skills** (clean-architecture, clean-code, tdd, git-conventions) are
**model-only** (not user-invocable) and simply reference the corresponding
`tools:rules-*` knowledge. They exist to allow other skills to load them when needed.

## Project and Feature Specifications

### Global Project Specification (`docs/001-project-spec.md`)

- Created **once** per project using the `tools:project-spec` skill
- Contains: project name, module path, language, framework, database, stages, **git settings**
- **Always available** as context for all features
- **Read-only** for feature development (only updated for project-wide changes)
- **Controls git workflow** for all features

### Feature Specifications (`docs/features/<feature>/001-spec.md`)

- Created **per feature** using the `tools:feature-spec` skill
- Contains: feature name, description, user stories, acceptance criteria, technical requirements
- **References** `docs/001-project-spec.md` for global context and git settings
- **Creates git branch** if `Git Enabled = yes` in project spec
- Allows features to be developed independently while following project conventions

## Workflows

### Project Setup Flow (run once)
```
1. tools:project-spec   → docs/001-project-spec.md   (global context + git settings)
2. tools:setup-project  → docs/002-setup.md           (scaffold project)
3. tools:design         → docs/003-design.md         (overall architecture)
4. tools:plan           → docs/tasks/001-*.md, ...   (numbered task files in a subfolder)
5. tools:implement      → docs/005-implementation.md
6. tools:verify         → docs/006-verification.md
7. tools:commit         → docs/008-commits.md        (commits to current branch)
8. tools:pr             → docs/009-pr.md             (creates PR if git enabled)
```

Run `/tools:orchestrate` to drive this entire flow automatically.

If `Git Enabled = yes`, the project will have git initialized and be ready for
feature development with branches and PRs.

### Feature Development Flow (run per feature)
```
1. tools:feature-spec   → docs/features/<feature>/001-spec.md + git branch + **draft PR opened immediately** (if enabled)
2. tools:design         → docs/features/<feature>/002-design.md
3. tools:plan           → docs/features/<feature>/tasks/001-*.md, ...
4. tools:implement      → docs/features/<feature>/004-implementation.md
5. tools:verify         → docs/features/<feature>/005-verification.md
6. tools:commit         → docs/features/<feature>/007-commits.md (commits to feature branch + pushes)
7. tools:pr             → docs/features/<feature>/008-pr.md (updates PR + **all PR checks passed**)
```

`/tools:orchestrate` runs this flow automatically:
- Detect existing `docs/001-project-spec.md`
- Check git settings
- Create feature branch if git enabled
- **Open a draft PR from the feature branch to main right after branch creation, before any work starts**
- Commit to feature branch (pushing after each commit so the PR stays current)
- **Confirm all PR checks passed before finishing**

### Git Branch Management

When `Git Enabled = yes`:

1. **Branch Creation + PR** (in `tools:feature-spec`):
   - Reads git settings from `docs/001-project-spec.md`
   - Creates branch: `feat/<feature-name>`, `fix/<feature-name>`, etc.
   - Switches to the new branch
   - Saves previous branch to `.vibe/feature-branches/<feature-name>.branch`
   - **Pushes the branch and opens a draft PR to main immediately** (before any work starts), recording the PR number in `.vibe/feature-branches/<feature-name>.pr`

2. **Commit** (in `tools:commit`):
   - Commits to the **current branch** (feature branch)
   - **Pushes after each commit** so the open PR stays current and CI re-runs

3. **PR Finalization** (in `tools:pr`):
   - Updates the existing draft PR from feature branch to main (creates it only if missing)
   - Marks it ready for review once local gates are green
   - **Waits until all PR checks pass (`gh pr checks`)** — the work is not finished until they do
   - Writes PR info to `docs/features/<feature>/008-pr.md`

4. **After Merge**:
   ```bash
   # Return to previous branch
   git checkout <previous-branch>
   
   # Optionally delete feature branch
   git branch -d <feature-branch>
   ```

## Important: The Project Spec is the Single Source of Truth

All feature specifications **must reference** `docs/001-project-spec.md` for:
- Language and framework conventions
- Database configuration
- Quality gates and testing requirements
- **Git settings and workflow**
- Deployment constraints
- Practice skills to follow

This ensures consistency across all features in the project.

## Git Configuration Reference

### Enable Git for a Project
In `docs/001-project-spec.md`:
```markdown
- **Git Enabled**: yes
- **Main Branch**: main
```

### Branch Naming Conventions
- `feat/<feature-name>` - New features
- `fix/<issue-name>` - Bug fixes
- `refactor/<description>` - Code refactoring
- `docs/<description>` - Documentation updates
- `chore/<description>` - Maintenance tasks

### PR Requirements
- ✅ All PRs are created as **draft** by default, **immediately after branch creation — before any implementation work**
- ✅ Every commit is pushed so the PR stays current
- ✅ **All PR checks (`gh pr checks`) must pass before the work is considered finished**
- ✅ PRs must be **reviewed and approved** before merging
- ✅ All **CI gates must pass** before merge
- ✅ PR targets the **main branch** (or custom if specified)
- ✅ PR contains **commit list** and **verification results**

### Git Commands
```bash
# Check current branch
git branch --show-current

# Create and switch to new branch
git checkout -b feat/my-feature

# Push branch to origin and open a draft PR immediately (before any work starts)
git push --set-upstream origin feat/my-feature
gh pr create --title "feat: add my feature" --body "..." --base main --head feat/my-feature --draft

# Push after each commit (keeps the PR current, CI re-runs)
git push

# Confirm all PR checks passed before finishing
gh pr checks <number>

# Return to previous branch
git checkout main
```
