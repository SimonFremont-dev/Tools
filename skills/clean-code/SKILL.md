---
name: clean-code
description: Apply clean code practices. References the always-on rules in tools:rules-clean-code.
user-invocable: false
---

# Clean Code Skill

This skill ensures that clean code practices are applied during the workflow.

## Rights granted while running this skill

Rights not listed here are **not** granted. This is a model-only, rule-based
skill: it changes no files and runs no commands.

| Path | Read | Write | Execute |
|---|---|---|---|
| `tools:rules-clean-code` (the referenced always-on rules) | yes | no | no |
| project source tree (to check compliance while loaded) | yes | no | no |

Executable commands: none.

## How it works

The actual rules are defined in `tools:rules-clean-code` and are **always-on**.
This skill simply references those rules and can be used by other skills (like `tools:implement`,
`tools:verify`) to ensure code quality.

## Rules Location

All clean code rules are in: `tools:rules-clean-code`

See that file for:
- Naming conventions (intent-revealing, booleans, collections)
- Function and structure rules (size, parameters, control flow)
- Error handling and comments (why not what)
- Code quality discipline (formatting, refactoring)
- Violations to catch in review

## When this skill is loaded

This skill is automatically loaded by:
- `tools:implement` skill (to ensure code quality during implementation)
- `tools:verify` skill (to check code during verification)
- `tools:orchestrate` skill (as part of the workflow)

It ensures that all code follows the clean code practices defined in the rules.
