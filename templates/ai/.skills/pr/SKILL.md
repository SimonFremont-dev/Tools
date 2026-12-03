---
name: pr
description: Open the pull request with a complete title and body. Step 7 of the project flow (orchestrated by the `orchestrate` skill).
input: docs/commits.md
output: docs/pr.md
---

# Pull request

Read the input `docs/commits.md` (and `docs/verification.md` for the gate
results) and write `docs/pr.md`, then create the PR with it.

## What goes in docs/pr.md

- **Title**: the conventional commit headline of the change
  (`<type>(<scope>): <description>`).
- **Body**: summary of what and why (from `docs/spec.md` / `docs/design.md`
  context), list of commits from `docs/commits.md`, verification results
  (gates table from `docs/verification.md`), and anything reviewers should
  look at first.
- Fill in the repo's PR template sections when one exists.

## Create the PR

- Push the branch and open the PR against `main` (`gh pr create --draft`
  unless the user asked for ready-for-review), with `--title`/`--body` from
  `docs/pr.md`.
- The six CI merge gates (`.rules/ci-gates.md`) must pass before merge.
