---
name: commit
description: Commit the verified changes with a conventional commit message and log it. Step 6 of the project flow (orchestrated by the `orchestrate` skill).
input: docs/verification.md
output: docs/commits.md
---

# Commit

Read the input `docs/verification.md`; refuse to commit unless it ends with
"all gates green: yes".

- Branch: conventional branch name per the `git-conventions` skill and
  `.hooks/pre-push.md` (e.g. `feat/<description>`), branched off `main`.
- Stage the changes, then commit with one conventional commit per logical
  change: `<type>[scope]: <description>` (imperative, lowercase, no trailing
  period; `!` for breaking changes). The `conventional-pre-commit` hook
  (`.hooks/pre-commit.md`) validates the message.
- Append an entry to `docs/commits.md` (create it if missing):
  `- <sha> <type>(<scope>): <description> — verified: all gates green`
