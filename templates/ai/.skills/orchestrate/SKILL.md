---
name: orchestrate
description: Orchestrate a whole project or feature from specification to a ready PR by running each step skill in order. Each step runs in a fresh child agent to prevent context accumulation. Includes automatic project setup and git workflow management. Supports both project-level and feature-level workflows. Debug skill runs automatically after verify if failures are detected.
input: user requirements (interactive) or existing spec files
output: docs/09-pr.md or docs/features/<feature>/08-pr.md
---

# Orchestrate a Project or Feature

**CORE BEHAVIOR**: Each workflow step runs in a **fresh child agent** spawned by the main agent. This prevents context from accumulating endlessly across sequential steps. Child agents report their results back to the main agent, which automatically triggers the next step.

Run the step skills in order for either **project setup** or **feature development**.
Each step reads its input file(s) and writes its output markdown file; the output
of one step is the input of the next, creating a fully file-driven chain.

The **debug skill** automatically runs after verify if any failures are detected.

## Agent Spawning Mechanism

### How It Works

1. **Main Agent (Orchestrator)**: Receives the orchestrate request and determines the workflow type (project or feature)
2. **Step Execution**: For each step, the main agent spawns a child agent with:
   - A unique name (e.g., `step-1-project-spec`, `step-2-setup-project`)
   - The step's skill name as the task
   - Instructions to complete the step and report back
3. **Child Agent**: Executes the step skill, writes output files, and reports completion
4. **Main Agent**: Waits for child completion, then automatically spawns the next step
5. **Result Collection**: Main agent aggregates all outputs and provides final summary

### Agent Communication Protocol

- Child agents MUST report completion by producing their expected output file(s)
- Child agents MUST use `tools.agents.send_message` to notify the main agent of:
  - Step completion
  - Any blocking issues
  - Files created/modified
- Main agent waits for each child using the `wait` function
- After waiting, main agent checks for output files and spawns the next step

## 📁 File Structure (Numbered by Step)

To make skill outputs clearer, all markdown files are organized with step-numbered prefixes
and feature files are grouped in their own folders.

### Project-Level Files
All project-level files are stored directly in `docs/` with numbered prefixes:
```
docs/
├── 01-project-spec.md     # Step 1: project-spec
├── 02-setup.md            # Step 2: setup-project
├── 03-design.md           # Step 3: design
├── tasks/                 # Step 4: plan (NEW: individual task files)
│   ├── 01-<task>.md
│   ├── 02-<task>.md
│   └── ...
├── 05-implementation.md   # Step 5: implement
├── 06-verification.md     # Step 6: verify
├── 07-debug-analysis.md   # Step 7: debug (auto if failures)
├── 08-commits.md          # Step 8: commit
└── 09-pr.md               # Step 9: pr
```

### Feature-Level Files
Feature files are stored in feature-specific folders under `docs/features/`:
```
docs/features/
└── <feature-name>/
    ├── 01-spec.md             # Step 1: feature-spec
    ├── 02-design.md           # Step 2: design
    ├── tasks/                 # Step 3: plan (NEW: individual task files)
    │   ├── 01-<task>.md
    │   ├── 02-<task>.md
    │   └── ...
    ├── 04-implementation.md   # Step 4: implement
    ├── 05-verification.md     # Step 5: verify
    ├── 06-debug-analysis.md   # Step 6: debug (auto if failures)
    ├── 07-commits.md          # Step 7: commit
    └── 08-pr.md               # Step 8: pr
```

## 🎯 Execution Workflow

### When Orchestrate is Invoked

1. **Determine Workflow Type**:
   - If `docs/01-project-spec.md` does NOT exist → **Project Setup Flow**
   - If `docs/01-project-spec.md` exists → **Feature Development Flow**
   - If user explicitly specifies "project" or "feature" → Use that type

2. **Initialize Orchestration**:
   - Create orchestration tracking file: `.vibe/orchestration/<workflow-type>/<timestamp>.json`
   - Store: workflow type, start time, step list, current step

3. **Spawn First Step Agent**:
   - Use `tools.agents.spawn` to create child agent for step 1
   - Pass the step name and required context
   - Child agent loads the appropriate skill and executes

4. **Wait and Monitor**:
   - Main agent calls `wait` to receive child's completion notification
   - On notification, check for output files
   - If files exist and are valid, spawn next step
   - If child reports failure, handle according to error recovery rules

5. **Automatic Progression**:
   - Each successful step automatically triggers the next
   - Main agent maintains state and passes context between steps
   - Debug step is spawned automatically if verify detects failures

## 📋 Project-Level Workflow (New Projects)

For creating a new project from scratch:

| # | Step | Skill | Child Agent | Input | Output | Purpose |
|---|------|-------|-------------|-------|--------|---------|
| 1 | Global project spec | `project-spec` | `step-1-project-spec` | user answers | `docs/01-project-spec.md` | Define global context + git settings |
| 2 | Project setup | `setup-project` | `step-2-setup-project` | `docs/01-project-spec.md` | `docs/02-setup.md` | Scaffold project structure |
| 3 | Technical design | `design` | `step-3-design` | `docs/01-project-spec.md`, `docs/02-setup.md` | `docs/03-design.md` | Overall architecture |
| 4 | Task plan | `plan` | `step-4-plan` | `docs/03-design.md` | `docs/tasks/01-*.md, 02-*.md, ...` | **NEW: Individual task files in tasks/ folder** |
| 5 | Implementation (TDD) | `implement` | `step-5-implement` | `docs/tasks/` folder OR specific task file | `docs/05-implementation.md` | Write code (accepts folder or specific file) |
| 6 | Tests + quality gates | `verify` | `step-6-verify` | `docs/05-implementation.md` | `docs/06-verification.md` | Validate everything |
| 7 | Debug analysis | `debug` | `step-7-debug` | `docs/06-verification.md` | `docs/07-debug-analysis.md` | **AUTO: Root cause analysis if failures** |
| 8 | Conventional commit | `commit` | `step-8-commit` | `docs/06-verification.md` + `docs/07-debug-analysis.md` | `docs/08-commits.md` | Commit to current branch |
| 9 | Pull request | `pr` | `step-9-pr` | `docs/08-commits.md` | `docs/09-pr.md` | Create PR (if git enabled) |

**Git behavior**: If `Git Enabled = yes` in 01-project-spec, `setup-project` initializes
git. All commits go to the current branch (usually main for project setup).

**Agent behavior**: Each step runs in its own child agent. The main agent waits for completion
before spawning the next. Context does NOT accumulate between steps.

**Debug behavior**: Step 7 (debug) runs automatically if `docs/06-verification.md` contains
any failures (FAIL patterns). If verification passes, debug is skipped.

## 🎯 Feature-Level Workflow (Existing Projects with Git)

For adding features to an existing project (where `docs/01-project-spec.md` exists
and `Git Enabled = yes`):

| # | Step | Skill | Child Agent | Input | Output | Purpose |
|---|------|-------|-------------|-------|--------|---------|
| 1 | Feature spec | `feature-spec` | `step-1-feature-spec` | user answers, `docs/01-project-spec.md` | `docs/features/<feature>/01-spec.md` + **git branch** | Define feature + create branch |
| 2 | Technical design | `design` | `step-2-design` | `docs/01-project-spec.md`, `docs/features/<feature>/01-spec.md` | `docs/features/<feature>/02-design.md` | Feature architecture |
| 3 | Task plan | `plan` | `step-3-plan` | `docs/features/<feature>/02-design.md` | `docs/features/<feature>/tasks/01-*.md, ...` | **NEW: Individual task files** |
| 4 | Implementation (TDD) | `implement` | `step-4-implement` | `docs/features/<feature>/tasks/` OR specific task file | `docs/features/<feature>/04-implementation.md` | Write feature code |
| 5 | Tests + quality gates | `verify` | `step-5-verify` | `docs/features/<feature>/04-implementation.md` | `docs/features/<feature>/05-verification.md` | Validate feature |
| 6 | Debug analysis | `debug` | `step-6-debug` | `docs/features/<feature>/05-verification.md` | `docs/features/<feature>/06-debug-analysis.md` | **AUTO: Root cause analysis if failures** |
| 7 | Conventional commit | `commit` | `step-7-commit` | `docs/features/<feature>/05-verification.md` + debug output | `docs/features/<feature>/07-commits.md` | Commit to feature branch |
| 8 | Pull request | `pr` | `step-8-pr` | `docs/features/<feature>/07-commits.md` | `docs/features/<feature>/08-pr.md` | Create PR from feature branch to main |

**Git behavior**: 
- Step 1 creates a new branch: `feat/<feature-name>` (or `fix/`, `refactor/`, etc.)
- Each step runs in a fresh child agent (no context accumulation)
- Steps 2-7 work on this feature branch
- Step 8 pushes the branch and creates a PR to main
- **All PRs must be reviewed and approved before merging**

**Agent behavior**: Child agents for feature steps have access to the feature branch context.
Each step reports back to the main agent which coordinates the workflow.

**Debug behavior**: Step 6 (debug) runs automatically if `docs/features/<feature>/05-verification.md`
contains any failures. If verification passes, debug is skipped.

## ⚙️ Git Workflow Details

### Project Setup with Git

When `Git Enabled = yes` in `docs/01-project-spec.md`:

1. **`setup-project`** (step 2) runs: `tools new ... --git`
2. Git repository is initialized
3. `core.hooksPath` is set to `githooks/` (if quality stage applied)
4. AI hooks are registered
5. Main branch (default: `main`) is ready for feature development

### Feature Development with Git

When starting a new feature with `Git Enabled = yes`:

1. **`feature-spec`** (step 1) runs and:
   - Reads `docs/01-project-spec.md` to check git settings
   - Asks for feature name and type
   - **Creates new branch**: `feat/<feature-name>` (or `fix/`, `refactor/`, etc.)
   - **Switches to that branch**
   - Saves previous branch to `.vibe/feature-branches/<feature-name>.branch`
   - Writes `docs/features/<feature>/01-spec.md`

2. **All subsequent steps** (design, plan, implement, verify, debug) work on this feature branch
   - Each runs in a fresh child agent spawned by the main agent

3. **`commit`** (step 7) runs and:
   - Commits changes to the **current branch** (feature branch)
   - Appends to `docs/features/<feature>/07-commits.md`
   - Does NOT push (pushing happens in PR step)

4. **`pr`** (step 8) runs and:
   - Reads `docs/01-project-spec.md` for main branch name
   - **Pushes feature branch** to origin: `git push --set-upstream origin <branch>`
   - **Creates PR** from feature branch to main: `gh pr create --base main --head <branch>`
   - Creates PR as **draft** by default
   - Writes PR info to `docs/features/<feature>/08-pr.md`
   - Provides PR URL to user

5. **After PR merge**:
   ```bash
   # Return to previous branch
   git checkout <previous-branch>
   
   # Optionally delete feature branch
   git branch -d <feature-branch>
   ```

### Without Git

When `Git Enabled = no` in `docs/01-project-spec.md`:

- `setup-project` runs without `--git` flag
- `feature-spec` does NOT create branches
- All work happens on the current branch
- Each step still runs in its own child agent
- `commit` commits to the current branch
- `pr` skips PR creation (or provides manual instructions)

## 🔄 Rules (Both Workflows)

- Run steps strictly in order; do not start a step whose input file is
  missing or stale — finish (or re-run) the previous step first.
- **NEW**: Each step runs in a fresh child agent to prevent context accumulation
- Steps are always sequential; concurrency applies only *within* the
  `implement` step, across independent tasks (see below).
- If the user already has a spec file (project or feature), start from that
  step instead of step 1.
- **Project spec is always available**: `docs/01-project-spec.md` provides global
  context and git settings that all steps reference.
- Practice skills (`tdd`, `clean-code`, `clean-architecture`, `git-conventions`), 
  tool skills (`sql-migrations`), and the always-on `.rules/` / `.hooks/` are applied
  *within* the steps, not as separate pipeline stages.
- The **debug skill** runs automatically after verify if failures are detected, or can
  be explicitly invoked at any time.
- After each step, the child agent summarizes for the main agent: what was written and where.
- If a step fails (e.g. gates not green in `verify`), fix and re-run that
  step and the following ones — never skip ahead.

## 🎪 Running independent tasks concurrently (multiplexer set)

Task files in `docs/tasks/` or `docs/features/<feature>/tasks/` mark each in-scope task as `parallel`
(with the tasks it may run alongside) or `sequential`. Run each batch of
parallel tasks concurrently in a terminal multiplexer session set —
**default: `tmux`** (set `MUX=zellij` or `MUX=screen` to switch).

- For each task in the batch, open a dedicated window in a session named
  after the project, e.g.:
  `tmux new-session -d -s <project> -n <task>` (first task) then
  `tmux new-window -t <project> -n <task>` for the others, and drive each
  with `tmux send-keys -t <project>:<task> '<agent command for the task>' Enter`.
- Wait for the whole batch: poll each window with
  `tmux capture-pane -t <project>:<task> -p` and read the result; a task is
  done when its agent reports completion or its output file exists.
- Collect and merge the batch results (code, implementation.md entries),
  resolve any conflict between tasks that touched the same area, then proceed
  to the next batch. Kill the session when done (`tmux kill-session -t <project>`)
  or reuse it for the next batch.
- Never run tasks concurrently when they touch the same files or when one
  task's output is another's input — those stay `sequential` in the task file.

## 📌 Quick Reference

### For a new project:
```
Use orchestrate -> (spawns child agents for each step)
  step-1: project-spec -> docs/01-project-spec.md
  step-2: setup-project -> docs/02-setup.md
  step-3: design -> docs/03-design.md
  step-4: plan -> docs/tasks/
  step-5: implement -> docs/05-implementation.md
  step-6: verify -> docs/06-verification.md
  step-7: debug (auto if failures) -> docs/07-debug-analysis.md
  step-8: commit -> docs/08-commits.md
  step-9: pr -> docs/09-pr.md
```
- Each step runs in a **fresh child agent**
- Context does NOT accumulate between steps
- Child agents report back to main agent
- Main agent automatically spawns next step on completion
- Creates `docs/01-project-spec.md` with git settings.
- If git enabled, initializes git repository.
- **Debug runs automatically if verify fails.**

### For a new feature (git enabled):
```
Use orchestrate -> (spawns child agents for each step)
  step-1: feature-spec -> docs/features/<feature>/01-spec.md + git branch
  step-2: design -> docs/features/<feature>/02-design.md
  step-3: plan -> docs/features/<feature>/tasks/
  step-4: implement -> docs/features/<feature>/04-implementation.md
  step-5: verify -> docs/features/<feature>/05-verification.md
  step-6: debug (auto if failures) -> docs/features/<feature>/06-debug-analysis.md
  step-7: commit -> docs/features/<feature>/07-commits.md
  step-8: pr -> docs/features/<feature>/08-pr.md
```
- Each step runs in a **fresh child agent**
- `feature-spec` creates branch `feat/<feature-name>`
- `plan` creates `docs/features/<feature>/tasks/` folder with individual task files
- `implement` accepts `docs/features/<feature>/tasks/` folder or a specific task file
- All work happens on this branch
- `pr` creates PR from feature branch to main
- **PR must be reviewed before merging**
- **Debug runs automatically if verify fails.**
- Main agent coordinates all child agents

### For a new feature (git disabled):
```
Use orchestrate -> (spawns child agents for each step)
  step-1: feature-spec -> docs/features/<feature>/01-spec.md
  step-2: design -> docs/features/<feature>/02-design.md
  step-3: plan -> docs/features/<feature>/tasks/
  step-4: implement -> docs/features/<feature>/04-implementation.md
  step-5: verify -> docs/features/<feature>/05-verification.md
  step-6: debug (auto if failures) -> docs/features/<feature>/06-debug-analysis.md
  step-7: commit -> docs/features/<feature>/07-commits.md
```
- Each step runs in a **fresh child agent**
- `plan` creates `docs/features/<feature>/tasks/` folder with individual task files
- `implement` accepts `docs/features/<feature>/tasks/` folder or a specific task file
- All work happens on current branch, no PR created.
- **Debug runs automatically if verify fails.**
- Main agent coordinates all child agents

## 🔒 Key Files and Directories

### Global (one per project):
- `docs/01-project-spec.md` - Global project specification + git settings
- `docs/02-setup.md` - Project structure info
- `docs/03-design.md` - Overall project architecture
- `docs/tasks/` - **NEW: Individual task files (01-*.md, 02-*.md, ...)**
- `docs/05-implementation.md`
- `docs/06-verification.md`
- `docs/07-debug-analysis.md` - **Root cause analysis (auto-generated if failures)**
- `docs/08-commits.md` - All commits (project + features)
- `docs/09-pr.md` - Main project PRs

### Per Feature:
- `docs/features/<feature>/01-spec.md` - Feature specification
- `docs/features/<feature>/02-design.md` - Feature architecture
- `docs/features/<feature>/tasks/` - **NEW: Individual task files (01-*.md, 02-*.md, ...)**
- `docs/features/<feature>/04-implementation.md`
- `docs/features/<feature>/05-verification.md`
- `docs/features/<feature>/06-debug-analysis.md` - **Root cause analysis (auto-generated if failures)**
- `docs/features/<feature>/07-commits.md` - Feature commits
- `docs/features/<feature>/08-pr.md` - Feature PR info

### Orchestration Tracking:
- `.vibe/orchestration/<workflow-type>/<timestamp>.json` - Tracks orchestration state
- `.vibe/feature-branches/<feature>.branch` - Stores previous branch for each feature

## ⚠️ Important: Agent-Based Orchestration Benefits

When using the updated orchestrate skill:
- ✅ **No context accumulation**: Each step runs in a fresh child agent
- ✅ **Automatic progression**: Main agent automatically spawns next step on completion
- ✅ **Isolated failures**: A failure in one step doesn't affect others' context
- ✅ **Clean state management**: Main agent maintains workflow state
- ✅ **Parallel capability**: Can extend to run parallel steps concurrently
- ✅ **Resource efficient**: Child agents are cleaned up after completion
- ✅ **All feature development happens in isolated branches**
- ✅ **Main branch always remains stable**
- ✅ **All changes can be reviewed before merging**
- ✅ **Git history remains clean and organized**
- ✅ **Multiple features can be developed in parallel**
- ✅ **All PRs must be reviewed and approved before merging**
- ✅ **Debug analysis is automatically generated when verification fails**
- ✅ **Tasks are now stored as individual files in tasks/ folders**
