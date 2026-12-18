# Setting up a new project

End-to-end: install the Tools plugin into Vibe, build the `tools` CLI, scaffold
the project, then let the orchestrated flow carry it from spec to PR.

## 1. Install the Tools plugin

From this repo's root (see [plugin.md](plugin.md) for all options):

```sh
mkdir -p ~/.vibe/plugins
ln -s "$(pwd)" ~/.vibe/plugins/tools
```

Then `/reload` in Vibe. The plugin provides the `tools:*` skills (start with
`/tools:orchestrate`), the `tools:<step>` subagents, the `tools:*` hooks, and the
`tools:rules-*` knowledge.

## 2. Build the CLI

```sh
go build -o bin/tools ./cmd/tools
./bin/tools list    # sanity check: stages, languages, databases
```

## 3. Scaffold the project

```sh
./bin/tools new myapp --lang go --module github.com/me/myapp \
  --db postgres --stages dev,quality,build,cicd,ai,docs,database --git
```

Or ask Vibe directly: `/tools:orchestrate` runs the project flow —
`tools:project-spec` interviews you and writes `docs/001-project-spec.md`,
`tools:setup-project` runs the `tools new` command above for you, then design →
plan → implement → verify → commit → pr, each step writing its numbered file
under `docs/`.

## 4. Day-to-day feature work

In the new project:

```sh
/tools:orchestrate          # detects docs/001-project-spec.md, runs the feature flow
```

The feature flow (`tools:feature-spec` → design → plan → implement → verify →
commit → pr) creates the `feat/<name>` branch, opens a **draft PR immediately**,
keeps it current with every push, and finishes only when **all PR checks pass**.

## 5. Updating an existing project

```sh
./bin/tools apply dev,quality,build --lang go --dir ./myapp --force
```

Re-renders the stage templates over the project; review the diff before
committing.

## Quality gates before committing (in this repo)

```sh
gofmt -l .        # must be empty
go vet ./...
go test ./...
go run ./cmd/tools list
```
