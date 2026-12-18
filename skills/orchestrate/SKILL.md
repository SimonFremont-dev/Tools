---
name: orchestrate
description: Orchestrate a whole project or feature from specification to a ready PR by spawning each step's dedicated subagent in order. Includes automatic project setup and git workflow management. Supports both project-level and feature-level workflows. Help-debug agent runs automatically after verify if failures are detected.
input: user requirements (interactive) or existing spec files
output: docs/009-pr.md or docs/features/<feature>/008-pr.md
---

# Orchestrate a Project or Feature

Run the step skills in order for either **project setup** or **feature development**,
delegating each step to its own subagent (see [Step agents](#step-agents)).
Each step reads its input file and writes its output markdown file; the output
of one step is the input of the next, creating a fully file-driven chain under `docs/`.

## Rights granted while running this skill

Rights not listed here are **not** granted. This skill delegates every step to
its step agent, so its own rights are deliberately narrow:

| Path | Read | Write | Execute |
|---|---|---|---|
| all of `docs/` and `docs/features/<feature>/` | yes | yes — only the implementation file, when merging a parallel task batch | no |
| `.vibe/feature-branches/` | yes | no — the `tools:feature-spec` agent writes the tracking files | no |
| project source tree | yes | no — the `tools:implement`/`tools:verify` agents write within their task rights | no |

Executable commands (execute rights): the agents spawn tool (one spawn per
step; concurrent spawns for parallel task batches) and read-only shell for
monitoring (`ls`, `cat`, `git status`, `git log`).

Every output file is **numbered with its step number** (zero-padded, 3 digits), so the
chain is visible in a plain file listing. The `tools:plan` step is the only one whose output
is a folder: one numbered file per task in a `tasks/` subfolder.

## Step agents

Each step runs as its own subagent, shipped by this plugin as
`tools:<step>` (in `ai.mistral.vibe/agents/<step>.toml`) and named after the
skill it runs. Spawning the step agent gives the step a fresh context with
only its own skills loadable, and the scope guard (plugin hook
`tools:scope-guard`) confines it to that skill's rights block — so in-scope
work never asks you for approval.

| Step | Agent (`config_name`) | Skills it may load |
|---|---|---|
| project-spec | `tools:project-spec` | `tools:project-spec` |
| setup-project | `tools:setup-project` | `tools:setup-project` |
| feature-spec | `tools:feature-spec` | `tools:feature-spec`, `tools:git-conventions` |
| design | `tools:design` | `tools:design`, `tools:clean-architecture` |
| plan | `tools:plan` | `tools:plan` |
| implement | `tools:implement` | `tools:implement`, `tools:tdd`, `tools:clean-code`, `tools:clean-architecture`, `tools:sql-migrations` |
| verify | `tools:verify` | `tools:verify` |
| help-debug | `tools:help-debug` | `tools:help-debug` |
| commit | `tools:commit` | `tools:commit`, `tools:git-conventions` |
| pr | `tools:pr` | `tools:pr`, `tools:git-conventions` |

To run a step: spawn its agent with the agents spawn tool, `config_name` set
to the agent name. The first message names the input file paths, the output
file the agent must write, and what to return (a short summary). Spawn
returns immediately: wait for the result, then check the output file exists
before starting the next step. If a step fails, fix and re-run that step and
the following ones — never skip ahead.

Agents inherit the session's model by default; see AGENTS.md ("Step agents")
for pinning a smaller, cheaper model per agent (opt-in).

### Project-level files (`docs/`)
```
docs/
├── 001-project-spec.md      # step 1: project-spec
├── 002-setup.md             # step 2: setup-project
├── 003-design.md            # step 3: design
├── tasks/                   # step 4: plan — one numbered file per task
│   ├── 001-<task>.md
│   ├── 002-<task>.md
│   └── ...
├── 005-implementation.md    # step 5: implement
├── 006-verification.md      # step 6: verify
├── 007-debug-analysis.md    # step 7: help-debug (auto if failures)
├── 008-commits.md           # step 8: commit
└── 009-pr.md                # step 9: pr
```

### Feature-level files (`docs/features/<feature>/`)
```
docs/features/<feature>/
├── 001-spec.md              # step 1: feature-spec
├── 002-design.md            # step 2: design
├── tasks/                   # step 3: plan — one numbered file per task
│   ├── 001-<task>.md
│   └── ...
├── 004-implementation.md    # step 4: implement
├── 005-verification.md      # step 5: verify
├── 006-debug-analysis.md    # step 6: help-debug (auto if failures)
├── 007-commits.md           # step 7: commit
└── 008-pr.md                # step 8: pr — updated + all PR checks confirmed
```

The **help-debug agent** automatically runs after verify if any failures are detected.

## Project-Level Workflow (New Projects)

For creating a new project from scratch. Each step runs as the subagent of
the same name (see [Step agents](#step-agents)); the Skill column names both
the skill the agent loads and the agent's `config_name`.

| # | Step | Skill | Input | Output | Purpose |
|---|------|-------|-------|--------|---------|
| 1 | Global project spec | `tools:project-spec` | user answers | `docs/001-project-spec.md` | Define global context + git settings |
| 2 | Project setup | `tools:setup-project` | `docs/001-project-spec.md` | `docs/002-setup.md` | Scaffold project structure |
| 3 | Technical design | `tools:design` | `docs/001-project-spec.md`, `docs/002-setup.md` | `docs/003-design.md` | Overall architecture |
| 4 | Task plan | `tools:plan` | `docs/003-design.md` | `docs/tasks/001-*.md, 002-*.md, ...` | Numbered task files in a subfolder |
| 5 | Implementation (TDD) | `tools:implement` | `docs/tasks/` | `docs/005-implementation.md` | Write code |
| 6 | Tests + quality gates | `tools:verify` | `docs/005-implementation.md` | `docs/006-verification.md` | Validate everything |
| 7 | Debug analysis | `tools:help-debug` | `docs/006-verification.md` | `docs/007-debug-analysis.md` | **AUTO: Root cause analysis if failures** |
| 8 | Conventional commit | `tools:commit` | `docs/006-verification.md` + `docs/007-debug-analysis.md` | `docs/008-commits.md` | Commit to current branch |
| 9 | Pull request | `tools:pr` | `docs/008-commits.md` | `docs/009-pr.md` | Create PR (if git enabled) |

**Git behavior**: If `Git Enabled = yes` in project-spec, `tools:setup-project` initializes
git. All commits go to the current branch (usually main for project setup).

**Debug behavior**: Step 7 (help-debug) runs automatically if `docs/006-verification.md` contains
any failures (FAIL patterns). If verification passes, help-debug is skipped.

## Feature-Level Workflow (Existing Projects with Git)

For adding features to an existing project (where `docs/001-project-spec.md` exists
and `Git Enabled = yes`). Each step runs as the subagent of the same name.

| # | Step | Skill | Input | Output | Purpose |
|---|------|-------|-------|--------|---------|
| 1 | Feature spec | `tools:feature-spec` | user answers, `docs/001-project-spec.md` | `docs/features/<feature>/001-spec.md` + **git branch + draft PR opened immediately** | Define feature + create branch + open PR |
| 2 | Technical design | `tools:design` | `docs/001-project-spec.md`, `docs/features/<feature>/001-spec.md` | `docs/features/<feature>/002-design.md` | Feature architecture |
| 3 | Task plan | `tools:plan` | `docs/features/<feature>/002-design.md` | `docs/features/<feature>/tasks/001-*.md, ...` | Numbered task files in a subfolder |
| 4 | Implementation (TDD) | `tools:implement` | `docs/features/<feature>/tasks/` | `docs/features/<feature>/004-implementation.md` | Write feature code |
| 5 | Tests + quality gates | `tools:verify` | `docs/features/<feature>/004-implementation.md` | `docs/features/<feature>/005-verification.md` | Validate feature |
| 6 | Debug analysis | `tools:help-debug` | `docs/features/<feature>/005-verification.md` | `docs/features/<feature>/006-debug-analysis.md` | **AUTO: Root cause analysis if failures** |
| 7 | Conventional commit | `tools:commit` | `docs/features/<feature>/005-verification.md` + help-debug output | `docs/features/<feature>/007-commits.md` | Commit to feature branch + push (PR stays current) |
| 8 | Pull request | `tools:pr` | `docs/features/<feature>/007-commits.md` | `docs/features/<feature>/008-pr.md` | Update PR from feature branch to main + **confirm all PR checks passed** |

**Git behavior**:
- Step 1 creates a new branch: `feat/<feature-name>` (or `fix/`, `refactor/`, etc.), pushes it, and **opens a draft PR to main immediately — before any work starts**
- Steps 2-7 work on this feature branch; step 7 (`tools:commit`) pushes after each commit so the PR stays current
- Step 8 updates the existing PR and waits until **all PR checks pass** — the work is not finished until they do
- **All PRs must be reviewed and approved before merging**

**Debug behavior**: Step 6 (help-debug) runs automatically if `docs/features/<feature>/005-verification.md`
contains any failures. If verification passes, help-debug is skipped.

## Git Workflow Details

### Project Setup with Git

When `Git Enabled = yes` in `docs/001-project-spec.md`:

1. **`tools:setup-project`** runs: `tools new ... --git`
2. Git repository is initialized
3. `core.hooksPath` is set to `githooks/` (if quality stage applied)
4. AI hooks are registered
5. Main branch (default: `main`) is ready for feature development

### Feature Development with Git

When starting a new feature with `Git Enabled = yes`:

1. **`tools:feature-spec`** runs and:
   - Reads `docs/001-project-spec.md` to check git settings
   - Asks for feature name and type
   - **Creates new branch**: `feat/<feature-name>` (or `fix/`, `refactor/`, etc.)
   - **Switches to that branch**
   - Saves previous branch to `.vibe/feature-branches/<feature-name>.branch`
   - **Pushes the branch and opens a draft PR to main immediately** (`gh pr create --draft`), before any work starts — so CI runs on every push
   - Records the PR number in `.vibe/feature-branches/<feature-name>.pr`
   - Writes `docs/features/<feature-name>/001-spec.md`

2. **All subsequent steps** (design, plan, implement, verify, help-debug) work on this feature branch

3. **`tools:commit`** runs and:
   - Commits changes to the **current branch** (feature branch)
   - **Pushes the branch** so the PR stays current and CI re-runs
   - Appends to `docs/features/<feature-name>/007-commits.md`

4. **`tools:pr`** runs and:
   - Reads `docs/001-project-spec.md` for main branch name
   - **Updates the existing draft PR** from feature branch to main (`gh pr edit`), or creates it if missing
   - Marks it ready for review once local gates are green (`gh pr ready`)
   - **Waits until all PR checks pass** (`gh pr checks`) — the flow is not finished until they do
   - Writes PR info to `docs/features/<feature>/008-pr.md`
   - Provides PR URL to user

5. **After PR merge**:
   - User should return to previous branch: `git checkout <previous-branch>`
   - Optionally delete feature branch: `git branch -d <feature-branch>`

### Without Git

When `Git Enabled = no` in `docs/001-project-spec.md`:

- `tools:setup-project` runs without `--git` flag
- `tools:feature-spec` does NOT create branches
- All work happens on the current branch
- `tools:commit` commits to the current branch
- `tools:pr` skips PR creation (or provides manual instructions)

## Rules (Both Workflows)

- Run steps strictly in order; do not start a step whose input file is
  missing or stale — finish (or re-run) the previous step first.
- Delegate every step to its step agent (see [Step agents](#step-agents));
  do not execute a step's skill inline in this session.
- Steps are always sequential; concurrency applies only *within* the
  `tools:implement` step, across independent tasks (see below).
- If the user already has a spec file (project or feature), start from that
  step instead of step 1.
- **Project spec is always available**: `docs/001-project-spec.md` provides global
  context and git settings that all steps reference.
- Practice skills (`tools:tdd`, `tools:clean-code`, `tools:clean-architecture`, `tools:git-conventions`),
  tool skills (`tools:sql-migrations`), and the always-on rules (plugin knowledge
  `tools:rules-*`) and hooks (plugin `tools:*` hooks) are applied
  *within* the step agents, not as separate pipeline stages.
- The **help-debug agent** runs automatically after verify if failures are detected, or can
  be explicitly invoked at any time.
- After each step, summarize for the user: what was written and where.
- If a step fails (e.g. gates not green in `tools:verify`), fix and re-run that
  step and the following ones — never skip ahead.

## Running independent tasks concurrently (step agents)

`docs/tasks/` (or `docs/features/<feature>/tasks/`) holds one numbered file per
task (`001-<task>.md`, `002-<task>.md`, ...); each file marks the task as `parallel`
(with the tasks it may run alongside) or `sequential`. Run each batch of
parallel tasks by spawning one `tools:implement` agent per task in the same turn —
tool calls in one turn run concurrently:

- Spawn each task's agent with `config_name` = `tools:implement`; the message names
  the task file (e.g. `docs/tasks/001-<task>.md`), points at its rights block,
  and asks for a per-task summary (in a parallel batch the agent does not
  write the shared implementation file).
- Wait for the whole batch and collect each agent's summary.
- Merge the summaries into the implementation file yourself (this is the one
  file this skill may write), resolve any conflict between tasks that touched
  the same area, then proceed to the next batch.
- Never run tasks concurrently when they touch the same files or when one
  task's output is another's input — those stay `sequential` in the plan.

## Quick Reference

### For a new project:
```
Use orchestrate -> project-spec -> setup-project -> design -> plan ->
implement -> verify -> help-debug (auto if failures) -> commit -> pr
```
Each step is spawned as its own plugin subagent (`tools:<step>`).
Creates `docs/001-project-spec.md` with git settings.
If git enabled, initializes git repository.
**Debug runs automatically if verify fails.**

### For a new feature (git enabled):
```
Use orchestrate -> feature-spec -> design -> plan -> implement -> verify ->
help-debug (auto if failures) -> commit -> pr
```
- `tools:feature-spec` creates branch `feat/<feature-name>` and **opens a draft PR to main immediately**
- All work happens on this branch; every commit is pushed so the PR stays current
- `tools:pr` updates the PR and **confirms all PR checks passed** before the work is finished
- **PR must be reviewed before merging**
- **Debug runs automatically if verify fails.**

### For a new feature (git disabled):
```
Use orchestrate -> feature-spec -> design -> plan -> implement -> verify ->
help-debug (auto if failures) -> commit
```
All work happens on current branch, no PR created.
**Debug runs automatically if verify fails.**

## Key Files and Directories

### Global (one per project):
- `docs/001-project-spec.md` - Global project specification + git settings
- `docs/002-setup.md` - Project structure info
- `docs/003-design.md` - Overall project architecture
- `docs/tasks/001-*.md, 002-*.md, ...` - Initial project tasks (one file per task)
- `docs/005-implementation.md`
- `docs/006-verification.md`
- `docs/007-debug-analysis.md` - **Root cause analysis (auto-generated if failures)**
- `docs/008-commits.md` - All project commits
- `docs/009-pr.md` - Main project PRs

### Per Feature (`docs/features/<feature>/`):
- `001-spec.md` - Feature specification
- `002-design.md` - Feature architecture
- `tasks/001-*.md, ...` - Feature tasks (one file per task)
- `004-implementation.md`
- `005-verification.md`
- `006-debug-analysis.md` - **Root cause analysis (auto-generated if failures)**
- `007-commits.md` - Feature commits
- `008-pr.md` - Feature PR info

### Step agents and enforcement (shipped by this plugin):
- `tools:<step>` (`ai.mistral.vibe/agents/<step>.toml`) - One subagent profile per step skill
- `tools:scope-guard` (`ai.mistral.vibe/hooks.toml`) - Scope guard: confines each step agent to its skill's rights
- `.vibe/config.toml` - Allowlists the step commands so in-scope calls never prompt
  (project/user config — a plugin cannot ship it; see `docs/plugin.md` in the Tools repo)

### Git Tracking:
- `.vibe/feature-branches/<feature>.branch` - Stores previous branch for each feature

## Important: Review Before Merge

When `Git Enabled = yes`:
- **All feature development happens in isolated branches**
- **Main branch always remains stable**
- **All changes can be reviewed before merging**
- **Git history remains clean and organized**
- **Multiple features can be developed in parallel**
- **All PRs must be reviewed and approved before merging**
- **The PR is opened as a draft before implementation starts, and all PR checks must pass before the work is finished**
- **Debug analysis is automatically generated when verification fails**
