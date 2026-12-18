---
name: tdd
description: Apply test-driven development workflow. References the always-on rules in tools:rules-tdd.
user-invocable: false
---

# TDD Skill

This skill ensures that test-driven development workflow is followed during implementation.

## Rights granted while running this skill

Rights not listed here are **not** granted. This is a model-only, rule-based
skill: it changes no files and runs no commands.

| Path | Read | Write | Execute |
|---|---|---|---|
| `tools:rules-tdd` (the referenced always-on rules) | yes | no | no |
| project source tree (to check compliance while loaded) | yes | no | no |

Executable commands: none.

## How it works

The actual rules are defined in `tools:rules-tdd` and are **always-on**.
This skill simply references those rules and can be used by the `tools:implement` skill
to ensure TDD compliance.

## Rules Location

All TDD rules are in: `tools:rules-tdd`

See that file for:
- The TDD cycle (Red → Green → Refactor)
- Test writing rules (structure, naming, AAA pattern)
- Test types (unit tests, integration tests)
- Test quality rules (coverage, performance, maintenance)
- CI integration
- Violations to catch in review

## When this skill is loaded

This skill is automatically loaded by:
- `tools:implement` skill (to ensure TDD workflow during implementation)
- `tools:verify` skill (to verify tests during verification)
- `tools:orchestrate` skill (as part of the workflow)

It ensures that all code is developed following the TDD principles defined in the rules.
