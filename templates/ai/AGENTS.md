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
    - **`project-spec`** — creates `docs/project-spec.md` (GLOBAL, one per project, includes git settings)
    - **`setup-project`** — automatically executes `tools new`/`tools apply` from project spec
    - **`feature-spec`** — creates `docs/features/<feature>-spec.md` + **git branch** (if git enabled)
    - **`commit`** — commits to **current branch** (feature branch if git enabled)
    - **`pr`** — creates PR from **current branch to main** (if git enabled)
  - `tdd`, `clean-code`, `clean-architecture` — practice skills (linkable to any
    project; prune the ones this project does not follow)
  - `sql-migrations` (Atlas: migrations/ + atlas.sum, atlas.hcl) and
    `git-conventions` (conventional commits + conventional branch names)
- Re-apply a stage: `tools apply <stage> --lang {{LANG}} --dir . [--force]`
  (build the CLI from the Tools repo: `go build -o bin/tools ./cmd/tools`).

## Git Workflow Settings

The project spec (`docs/project-spec.md`) contains **git settings** that control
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
- `setup-project` initializes git with `--git` flag
- `feature-spec` creates a new branch for each feature
- `commit` commits to the current (feature) branch
- `pr` pushes the branch and creates a PR to main
- **All PRs must be reviewed and approved before merging**

**When `Git Enabled = no`:**
- No git operations are performed
- All work happens on the current branch
- No PRs are created automatically

## Project and Feature Specifications

### Global Project Specification (`docs/project-spec.md`)

- Created **once** per project using the `project-spec` skill
- Contains: project name, module path, language, framework, database, stages, **git settings**
- **Always available** as context for all features
- **Read-only** for feature development (only updated for project-wide changes)
- **Controls git workflow** for all features

### Feature Specifications (`docs/features/<feature>-spec.md`)

- Created **per feature** using the `feature-spec` skill
- Contains: feature name, description, user stories, acceptance criteria, technical requirements
- **References** `docs/project-spec.md` for global context and git settings
- **Creates git branch** if `Git Enabled = yes` in project spec
- Allows features to be developed independently while following project conventions

## Workflows

### Project Setup Flow (run once)
```
1. project-spec     → docs/project-spec.md   (global context + git settings)
2. setup-project    → docs/setup.md           (scaffold project)
3. design           → docs/design.md         (overall architecture)
4. plan             → docs/plan.md           (initial tasks)
5. implement        → docs/implementation.md
6. verify           → docs/verification.md
7. commit           → docs/commits.md        (commits to current branch)
8. pr               → docs/pr.md             (creates PR if git enabled)
```

Use `orchestrate` skill to run this entire flow automatically.

If `Git Enabled = yes`, the project will have git initialized and be ready for
feature development with branches and PRs.

### Feature Development Flow (run per feature)
```
1. feature-spec     → docs/features/<feature>-spec.md + git branch (if enabled)
2. design           → docs/features/<feature>-design.md
3. plan             → docs/features/<feature>-plan.md
4. implement        → docs/features/<feature>-implementation.md
5. verify           → docs/features/<feature>-verification.md
6. commit           → append to docs/commits.md (commits to feature branch)
7. pr               → docs/features/<feature>-pr.md (creates PR to main)
```

Use `orchestrate` skill to run this flow, which will automatically:
- Detect existing `docs/project-spec.md`
- Check git settings
- Create feature branch if git enabled
- Commit to feature branch
- Create PR from feature branch to main

### Git Branch Management

When `Git Enabled = yes`:

1. **Branch Creation** (in `feature-spec`):
   - Reads git settings from `docs/project-spec.md`
   - Creates branch: `feat/<feature-name>`, `fix/<feature-name>`, etc.
   - Switches to the new branch
   - Saves previous branch to `.vibe/feature-branches/<feature-name>.branch`

2. **Commit** (in `commit`):
   - Commits to the **current branch** (feature branch)
   - Does NOT push (pushing happens in PR step)

3. **PR Creation** (in `pr`):
   - Pushes feature branch to origin
   - Creates PR from feature branch to main
   - Creates PR as **draft** by default
   - Writes PR info to `docs/features/<feature>-pr.md`

4. **After Merge**:
   ```bash
   # Return to previous branch
   git checkout <previous-branch>
   
   # Optionally delete feature branch
   git branch -d <feature-branch>
   ```

## Important: The Project Spec is the Single Source of Truth

All feature specifications **must reference** `docs/project-spec.md` for:
- Language and framework conventions
- Database configuration
- Quality gates and testing requirements
- **Git settings and workflow**
- Deployment constraints
- Practice skills to follow

This ensures consistency across all features in the project.

## Git Configuration Reference

### Enable Git for a Project
In `docs/project-spec.md`:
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
- ✅ All PRs are created as **draft** by default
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

# Push branch to origin
git push --set-upstream origin feat/my-feature

# Create PR with GitHub CLI
gh pr create --title "feat: add my feature" --body "..." --base main --head feat/my-feature --draft

# Return to previous branch
git checkout main
```
