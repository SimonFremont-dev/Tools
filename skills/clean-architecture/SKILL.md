---
name: clean-architecture
description: Apply clean architecture rules to the codebase. References the always-on rules in tools:rules-clean-architecture.
user-invocable: false
---

# Clean Architecture Skill

This skill ensures that clean architecture rules are applied during the workflow.

## Rights granted while running this skill

Rights not listed here are **not** granted. This is a model-only, rule-based
skill: it changes no files and runs no commands.

| Path | Read | Write | Execute |
|---|---|---|---|
| `tools:rules-clean-architecture` (the referenced always-on rules) | yes | no | no |
| project source tree (to check compliance while loaded) | yes | no | no |

Executable commands: none.

## How it works

The actual rules are defined in `tools:rules-clean-architecture` and are **always-on**.
This skill simply references those rules and can be used by other skills (like `tools:design`,
`tools:implement`) to ensure architecture compliance.

## Rules Location

All clean architecture rules are in: `tools:rules-clean-architecture`

See that file for:
- The dependency rule
- Layers (domain, use cases, interface adapters, frameworks)
- Ports and adapters pattern
- Dependency injection
- Practical rules and violations

## When this skill is loaded

This skill is automatically loaded by:
- `tools:design` skill (to ensure architecture compliance)
- `tools:implement` skill (to follow architecture during implementation)
- `tools:orchestrate` skill (as part of the workflow)

It ensures that all code follows the clean architecture principles defined in the rules.
