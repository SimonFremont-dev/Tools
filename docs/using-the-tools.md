# Using the tools CLI

`tools` scaffolds projects from the `templates/` collection in this repo and
re-applies stages to existing projects.

## Build

```sh
go build -o bin/tools ./cmd/tools
./bin/tools list
```

`list` prints the available stages, bootstrap languages, and databases.

## Commands

```sh
# scaffold a new project
tools new <project> --lang go --db postgres[,mysql] [--module PATH] [--dir DIR]
        [--stages dev,quality,build,cicd,kubernetes,ai,docs,database] [--git] [--force]
        [--tools-dir PATH]

# add or re-apply one stage to an existing project
tools apply <stage> --dir DIR [--lang go] [--db postgres] [--project NAME] [--force]
        [--tools-dir PATH]
```

- `--git` runs `git init` in the new project and points `core.hooksPath` at
  `githooks/` when the quality stage was applied.
- `--tools-dir PATH` symlinks the `.vibe/` hooks, skills, rules and agents from
  the Tools repo into the project instead of copying them.
- `new`/`apply` register `.hooks/hooks.json` into `.vibe/settings.json` when the
  project ships an AI hooks manifest.

Environment variables: `TOOLS_LANG` (default `go`) and `TOOLS_DB` (default
`postgres`) provide the defaults for `--lang` and `--db`.

## Stages, languages, databases

- Stages (from `templates/`): `bootstrap` (always applied), `dev`, `quality`,
  `build`, `cicd`, `kubernetes`, `ai`, `docs`, `database`.
- Languages (`templates/bootstrap/<lang>/`): `go`, `node`, `python`, `react`.
- Databases (`templates/database/<db>/`): `postgres`, `mysql`, `sqlite`;
  comma-separate for several engines.

## Placeholders

Templates are rendered before writing; the engine fails on any unresolved
`{{PLACEHOLDER}}`:

| Placeholder | Meaning |
|---|---|
| `{{PROJECT}}` | project name |
| `{{MODULE}}` | module/import path (default: project name) |
| `{{LANG}}` | language key |
| `{{YEAR}}` | current year |
| `{{IMAGE}}` | `ghcr.io/<owner>/<repo>` for github.com modules, else project name |
| `{{DB}}` / `{{DBENV}}` | database engine / uppercased engine (env var names) |

Placeholders also work in file and directory names (`cmd/{{PROJECT}}/main.go`).
Files ending in `.tmpl` are written without the suffix; `*.sh` and `githooks/`
files are written executable. Full rules: [conventions.md](conventions.md).

## Prompt templates

`prompts/` holds ready-made prompt templates for an AI agent:
[setup-project.md](../prompts/setup-project.md) drives a full project setup from
this repo, [review-pr.md](../prompts/review-pr.md) reviews a pull request.
