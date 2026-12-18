# The Tools Mistral Vibe plugin

This repository is also a native [Agent Plugins 1.0](https://agent-plugins.org/schemas/1.0.0/plugin.schema.json)
package: the repo root is the plugin directory, named `tools`. All the AI workflow
assets (skills, step agents, hooks, rules) that used to be scaffolded into
projects as `.vibe/` and `.rules/` files are shipped here as plugin components
instead — the `ai` scaffold stage now renders only `AGENTS.md`. The remaining
templates stay in `templates/` — they are inputs to the `tools` CLI, not
plugin components (see [using-the-tools.md](using-the-tools.md)).

## Layout

```
plugin.json                     # Agent Plugins 1.0 manifest + ai.mistral.vibe extension
skills/                         # 17 skills, named tools:<skill> at runtime
├── orchestrate/                 #   drives the whole project/feature flow
├── project-spec/  setup-project/  feature-spec/  design/  plan/
├── implement/  verify/  help-debug/  commit/  pr/
├── tdd/  clean-code/  clean-architecture/  git-conventions/   (model-only)
└── sql-migrations/
ai.mistral.vibe/
├── agents/                     # one subagent per step, named tools:<step>
│   └── project-spec.toml, setup-project.toml, feature-spec.toml, design.toml,
│       plan.toml, implement.toml, verify.toml, help-debug.toml, commit.toml, pr.toml
├── hooks.toml                  # runtime names prefixed tools:
│   ├── tools:ding / tools:stop-ding   notification + session_end sounds
│   ├── tools:scope-guard             confines each step agent to its skill's rights
│   └── tools:guard-env              denies reading .env files
├── hooks/                      # hook scripts + sounds/ (run from the plugin root)
│   └── notify.sh, guard_scope.py, guard_env.py, sounds/*.wav
└── knowledge/                  # the always-on rules, named tools:rules-<name>
    └── rules-tdd/, rules-clean-code/, rules-clean-architecture/,
        rules-git-conventions/, rules-ci-gates/, rules-pre-commit/,
        rules-pre-push/, rules-db-lint/, rules-go-conventions/
```

## Install

User-global (available in every project):

```sh
mkdir -p ~/.vibe/plugins
ln -s "$(pwd)" ~/.vibe/plugins/tools   # from this repo's root
```

Project scope (requires the project folder to be trusted):

```sh
mkdir -p /path/to/project/.vibe/plugins
ln -s /path/to/Tools /path/to/project/.vibe/plugins/tools
```

Then run `/reload` in Vibe to pick the plugin up without restarting. Skills are
reachable as `/tools:orchestrate`, `/tools:feature-spec`, etc.; agents as
`tools:project-spec`, ...; knowledge as `tools:rules-tdd`, ...

## What a plugin cannot ship

A plugin has no `config.toml` component, so the zero-prompt command allowlist
the scaffolded projects get in `.vibe/config.toml` is not part of the plugin.
Add it to the project's `.vibe/config.toml` (or the user's `~/.vibe/config.toml`)
when you want in-scope step-agent commands to run prompt-free:

```toml
[tools.bash]
allowlist_extra = [
  "make *", "atlas *", "go build *", "go doc *", "bin/tools *",
  "ls *", "cat *", "grep *", "rg *", "find *", "head *", "tail *", "wc *",
  "git status *", "git log *", "git show *", "git diff *", "git rev-parse *",
  "git branch --show-current", "git stash *", "git checkout -b *", "git add *",
  "git commit *", "git push *", "git init *", "git config *", "gh pr *", "gh run *",
]
```

The `tools:scope-guard` hook still confines each step agent to its skill's
rights block and denies force-push for every agent, independently of this
allowlist.

## Relationship to the scaffold

The plugin package at this repo's root is the single source of truth for the
AI workflow. The scaffold no longer installs any of it: `templates/ai/`
contains only the `AGENTS.md` project-instructions template, and
`tools new`/`tools apply` have no `--tools-dir` symlink mode or AI-hook
registration. New projects get `AGENTS.md` from the `ai` stage and everything
else from this plugin.
