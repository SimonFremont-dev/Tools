# Tools

A library of tools to setup and run projects quickly.

Two parts:

- a Go library: `env` (load `.env` files), `command` (run/capture external commands), and the root `tools` package (the scaffold engine)
- a `templates/` collection organized by project stage, rendered by the CLI into new projects

The repo root is also a native **Mistral Vibe plugin** (`plugin.json`, Agent
Plugins 1.0): the `templates/ai/` content — step skills, step agents, hooks and
rules — is packaged as plugin components under `skills/` and `ai.mistral.vibe/`.
Install it with `ln -s "$(pwd)" ~/.vibe/plugins/tools` and `/reload`; see
[docs/plugin.md](docs/plugin.md). Usage of the CLI and new-project setup:
[docs/using-the-tools.md](docs/using-the-tools.md) and
[docs/setting-up-a-new-project.md](docs/setting-up-a-new-project.md).

## Usage

```sh
go build -o bin/tools ./cmd/tools

# see what is available
./bin/tools list

# scaffold a new Go project with the local-dev stage
./bin/tools new myapp --lang go --module github.com/me/myapp --stages dev --git

# add a stage to an existing project
./bin/tools apply dev --lang go --dir ./myapp
```

Placeholders (`{{PROJECT}}`, `{{MODULE}}`, ...) are documented in [docs/conventions.md](docs/conventions.md).
The master prompt template for having an AI set up a project from this repo is [prompts/setup-project.md](prompts/setup-project.md).

## Project Structure

tools/
- cmd/tools/		- CLI entry point (list, new, apply)
- command/		- run and capture external commands
- env/			- load KEY=VALUE pairs from env files
- prompts/		- prompt templates to give an AI (setup todos, reviews)
- templates/		- project templates by stage (bootstrap, dev, quality, build, cicd, kubernetes, ai, docs, database)
- docs/			- conventions for templates and placeholders
- scaffold.go		- embed + render engine for templates/
- go.mod			- Go module file
- LICENSE			- Apache 2.0
- README.md		- This file

## Development

```sh
make test    # go test ./...
make lint    # golangci-lint run ./... (all linters, see .golangci.yml)
make smoke   # scaffold a demo project with all stages and run it
```

CI runs on every PR (`.github/workflows/ci.yml`): format, lint, test, build+smoke.

## Updating Projects

To update an existing project to the current Tools standards:

### Re-apply templates

```sh
# Re-apply a specific stage to an existing project
./bin/tools apply dev --lang go --dir ./myapp

# Re-apply multiple stages
./bin/tools apply dev,quality,build --lang go --dir ./myapp
```

This re-renders all templates for the specified stages into your project directory, overwriting existing files. Review changes carefully before committing.

### Template Conventions

When adding or modifying templates:
- Place templates under `templates/<stage>/[<lang>/]`
- Use documented placeholders: `{{PROJECT}}`, `{{MODULE}}`, `{{LANG}}`, `{{YEAR}}`, `{{IMAGE}}`
- `.tmpl` suffix is automatically stripped on render
- Shell scripts (`*.sh`) must be executable
- **No unresolved placeholders allowed** — the engine will fail on any remaining `{{PLACEHOLDER}}`

See [docs/conventions.md](docs/conventions.md) for full placeholder documentation.

### Quality Checks Before Committing

Run these checks before every commit:

```sh
gofmt -l .        # must produce no output (empty)
go vet ./...      # static analysis
go test ./...      # all tests must pass
go run ./cmd/tools list  # verify templates load correctly
```

These same checks run in CI (`.github/workflows/ci.yml`).
