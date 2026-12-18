---
name: git-conventions
description: Apply git conventions for commits and branches. References the always-on rules in tools:rules-git-conventions.
user-invocable: false
---

# Git Conventions Skill

This skill ensures that git conventions are followed for commits and branches.

## Rights granted while running this skill

Rights not listed here are **not** granted. This is a model-only, rule-based
skill: it changes no files and runs no commands.

| Path | Read | Write | Execute |
|---|---|---|---|
| `tools:rules-git-conventions` (the referenced always-on rules) | yes | no | no |
| project source tree (to check compliance while loaded) | yes | no | no |

Executable commands: none.

## How it works

The actual conventions are defined in `tools:rules-git-conventions` and are **always-on**.
They are enforced by:
- Pre-commit hooks (validates commit messages)
- Pre-push hooks (validates branch names)
- CI gates (validates both)

This skill simply references those rules and can be used by other skills to ensure
git compliance.

## Rules Location

All git conventions are in: `tools:rules-git-conventions`

See that file for:
- Conventional Commits v1.0.0 specification
- Commit message format, types, and examples
- Conventional Branch Names
- Branch format, types, and examples
- Branch management workflow
- Pull request requirements

## Enforcement

These conventions are enforced by:
- `tools:rules-pre-commit` (commit message validation)
- `tools:rules-pre-push` (branch name validation)
- `tools:rules-ci-gates` (CI gate definitions)
- `githooks/` directory (hook implementations)

## When this skill is loaded

This skill is automatically loaded by:
- `tools:commit` skill (to ensure conventional commit messages)
- `tools:pr` skill (to ensure conventional branch names and PR format)
- `tools:feature-spec` skill (to create properly named branches)
- `tools:orchestrate` skill (as part of the workflow)

It ensures that all git operations follow the conventions defined in the rules.
