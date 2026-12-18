---
name: rules-pre-push
description: "Pre-push hook rules: branch name validation and the checks run before every push."
display_name: "Rules: Pre Push"
---

# pre-push hook — conventional branch names

Enforced by `githooks/pre-push` → `scripts/check-branch-name.sh`
(https://conventionalbranch.org/): `<type>/<description>` with the conventional
commit types, e.g. `feat/user-login`. `main`/`master` are exempt.

Activated by `git config core.hooksPath githooks`:

- automatically when scaffolding with `tools new <name> --git` (if the
  quality stage was applied),
- or manually at any time with `make hooks`.

Also enforced on PRs by the `pre-checks` CI gate
(`scripts/check-branch-name.sh "$GITHUB_HEAD_REF"`).
