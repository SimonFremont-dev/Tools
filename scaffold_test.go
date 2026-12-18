package tools

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestStagesAndLangs(t *testing.T) {
	stages, err := Stages()
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"bootstrap", "dev", "quality", "build", "cicd", "kubernetes", "ai", "docs", "database"} {
		if !contains(stages, want) {
			t.Errorf("Stages() = %v, missing %s", stages, want)
		}
	}

	langs, err := Langs()
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"go", "node", "python"} {
		if !contains(langs, want) {
			t.Errorf("Langs() = %v, missing %s", langs, want)
		}
	}

	if contains(langs, "common") {
		t.Errorf("Langs() = %v, must not list the common directory", langs)
	}
}

func TestNew(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "demo")

	vars := DefaultVars("demo", "github.com/me/demo", "go", "postgres")

	if err := New("demo", "go", "postgres", []string{"dev"}, dir, vars, false, ""); err != nil {
		t.Fatalf("New() error = %v", err)
	}

	gomod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(gomod), "module github.com/me/demo") {
		t.Errorf("go.mod = %q, want module github.com/me/demo", gomod)
	}

	data, err := os.ReadFile(filepath.Join(dir, "cmd", "demo", "main.go"))
	if err != nil {
		t.Fatalf("rendered cmd/demo/main.go missing: %v", err)
	}

	if placeholderRe.Match(data) {
		t.Errorf("main.go still contains placeholders: %q", data)
	}

	gitignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(gitignore), ".env") {
		t.Error(".gitignore must ignore .env (credentials stay local)")
	}

	for _, f := range []string{"Makefile", ".env.example", "docker-compose.yml", ".gitignore", ".editorconfig", ".gitattributes", "LICENSE", "README.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("expected %s in scaffolded project: %v", f, err)
		}
	}

	for _, other := range []string{"node", "python"} {
		if _, err := os.Stat(filepath.Join(dir, other)); err == nil {
			t.Errorf("scaffolded project must not contain the %q language directory", other)
		}
	}

	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if placeholderRe.Match(data) {
			t.Errorf("%s contains an unresolved placeholder", path)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestNewNonEmptyDir(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("x"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	vars := DefaultVars("demo", "", "go", "postgres")
	err = New("demo", "go", "postgres", nil, dir, vars, false, "")
	if err == nil {
		t.Error("New() into a non-empty dir: want an error, got nil")
	}

	err = New("demo", "go", "postgres", nil, dir, vars, true, "")

	if err != nil {
		t.Errorf("New() with force: error = %v", err)
	}
}

func TestApply(t *testing.T) {
	dir := t.TempDir()

	vars := DefaultVars("demo", "", "go", "postgres")

	if err := New("demo", "go", "postgres", nil, dir, vars, false, ""); err != nil {
		t.Fatal(err)
	}

	if err := Apply("dev", "go", "postgres", dir, vars, false, ""); err != nil {
		t.Fatalf("Apply(dev) error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "Makefile")); err != nil {
		t.Errorf("Makefile missing after Apply: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte("# custom\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Apply("dev", "go", "postgres", dir, vars, false, ""); err == nil {
		t.Error("Apply() over an existing file without force: want an error, got nil")
	}

	if err := Apply("dev", "go", "postgres", dir, vars, true, ""); err != nil {
		t.Errorf("Apply() with force: error = %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "Makefile"))
	if err != nil || string(data) == "# custom\n" {
		t.Errorf("Apply() with force did not overwrite Makefile: %q, %v", data, err)
	}

	if err := Apply("bootstrap", "go", "postgres", dir, vars, false, ""); err == nil {
		t.Error("Apply(bootstrap): want an error, got nil")
	}
}

func TestNewWithDevAndQualityStages(t *testing.T) {
	langFiles := map[string][]string{
		"go":     {"Makefile.lang", ".tool-versions", ".golangci.yml", "scripts/lint-report.sh", ".goreleaser.yaml", "Dockerfile", ".dockerignore", ".github/workflows/ci.yml", ".github/workflows/cd.yml", ".github/workflows/docker.yml", ".github/workflows/release.yml", ".github/dependabot.yml", ".github/pull_request_template.md", ".github/ISSUE_TEMPLATE/bug_report.yml", "PIPELINE.md", "deployments/kustomization.yaml", "deployments/deployment.yaml", "deployments/service.yaml", "deployments/ingress.yaml", "deployments/hpa.yaml", "deployments/overlays/dev/kustomization.yaml", "deployments/overlays/staging/kustomization.yaml", "deployments/overlays/prod/kustomization.yaml", "skaffold.yaml", "AGENTS.md", ".vibe/skills/project-spec/SKILL.md", ".vibe/hooks.toml", ".vibe/hooks/notify.sh", ".vibe/hooks/sounds/ding.wav", ".rules/pre-commit.md", ".rules/pre-push.md", ".rules/ci-gates.md", ".rules/db-lint.md", ".rules/go-conventions.md", ".vibe/skills/orchestrate/SKILL.md", ".vibe/skills/design/SKILL.md", ".vibe/skills/plan/SKILL.md", ".vibe/skills/implement/SKILL.md", ".vibe/skills/verify/SKILL.md", ".vibe/skills/commit/SKILL.md", ".vibe/skills/pr/SKILL.md", ".vibe/skills/tdd/SKILL.md", ".vibe/skills/clean-code/SKILL.md", ".vibe/skills/clean-architecture/SKILL.md", "docs/README.md", "docs/spec.md", "docs/adr/0000-template.md", "docs/runbook.md", "docs/git-workflow.md", "CONTRIBUTING.md", "atlas.postgres.hcl", ".env.postgres.example", "migrations/README.md", "scripts/check-branch-name.sh", "githooks/pre-push", ".vibe/skills/sql-migrations/SKILL.md", ".vibe/skills/git-conventions/SKILL.md"},
		"node":   {"Makefile.lang", ".tool-versions", "eslint.config.js", ".prettierrc", "commitlint.config.js", "Dockerfile", ".dockerignore", ".github/workflows/ci.yml", ".github/workflows/cd.yml", ".github/workflows/docker.yml", ".github/dependabot.yml", ".github/pull_request_template.md", "PIPELINE.md", "AGENTS.md", ".vibe/skills/project-spec/SKILL.md", ".vibe/hooks.toml", ".vibe/hooks/notify.sh", ".vibe/hooks/sounds/ding.wav", ".rules/pre-commit.md", ".rules/pre-push.md", ".rules/ci-gates.md", ".rules/db-lint.md", ".vibe/skills/orchestrate/SKILL.md", ".vibe/skills/design/SKILL.md", ".vibe/skills/plan/SKILL.md", ".vibe/skills/implement/SKILL.md", ".vibe/skills/verify/SKILL.md", ".vibe/skills/commit/SKILL.md", ".vibe/skills/pr/SKILL.md", ".vibe/skills/tdd/SKILL.md", ".vibe/skills/clean-code/SKILL.md", ".vibe/skills/clean-architecture/SKILL.md", "docs/README.md", "docs/spec.md", "docs/adr/0000-template.md", "docs/runbook.md", "docs/git-workflow.md", "CONTRIBUTING.md", "atlas.postgres.hcl", ".env.postgres.example", "migrations/README.md", "scripts/check-branch-name.sh", "githooks/pre-push", ".vibe/skills/sql-migrations/SKILL.md", ".vibe/skills/git-conventions/SKILL.md"},
		"python": {"Makefile.lang", ".tool-versions", "ruff.toml", "mypy.ini", "Dockerfile", ".dockerignore", ".github/workflows/ci.yml", ".github/workflows/cd.yml", ".github/workflows/docker.yml", ".github/dependabot.yml", ".github/pull_request_template.md", "PIPELINE.md", "AGENTS.md", ".vibe/skills/project-spec/SKILL.md", ".vibe/hooks.toml", ".vibe/hooks/notify.sh", ".vibe/hooks/sounds/ding.wav", ".rules/pre-commit.md", ".rules/pre-push.md", ".rules/ci-gates.md", ".rules/db-lint.md", ".vibe/skills/orchestrate/SKILL.md", ".vibe/skills/design/SKILL.md", ".vibe/skills/plan/SKILL.md", ".vibe/skills/implement/SKILL.md", ".vibe/skills/verify/SKILL.md", ".vibe/skills/commit/SKILL.md", ".vibe/skills/pr/SKILL.md", ".vibe/skills/tdd/SKILL.md", ".vibe/skills/clean-code/SKILL.md", ".vibe/skills/clean-architecture/SKILL.md", "docs/README.md", "docs/spec.md", "docs/adr/0000-template.md", "docs/runbook.md", "docs/git-workflow.md", "CONTRIBUTING.md", "atlas.postgres.hcl", ".env.postgres.example", "migrations/README.md", "scripts/check-branch-name.sh", "githooks/pre-push", ".vibe/skills/sql-migrations/SKILL.md", ".vibe/skills/git-conventions/SKILL.md"},
	}
	for lang, files := range langFiles {
		t.Run(lang, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the ai stage installs user-level hooks into ~/.vibe

			dir := filepath.Join(t.TempDir(), "demo")

			vars := DefaultVars("demo", "", lang, "postgres")

			if err := New("demo", lang, "postgres", []string{"dev", "quality", "build", "cicd", "kubernetes", "ai", "docs", "database"}, dir, vars, false, ""); err != nil {
				t.Fatalf("New() error = %v", err)
			}

			for _, f := range append(files, ".pre-commit-config.yaml", ".markdownlint.json", "Makefile") {
				if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
					t.Errorf("lang %s: expected %s: %v", lang, f, err)
				}
			}

			data, err := os.ReadFile(filepath.Join(dir, "Makefile.lang"))
			if err != nil {
				t.Fatal(err)
			}

			if placeholderRe.Match(data) {
				t.Errorf("lang %s: Makefile.lang has unresolved placeholders: %q", lang, data)
			}

			for _, cmd := range []string{"FMT_CMD", "FMT_CHECK_CMD", "SECURITY_CMD"} {
				if !strings.Contains(string(data), cmd+" =") {
					t.Errorf("lang %s: Makefile.lang missing %s", lang, cmd)
				}
			}

			mk, err := os.ReadFile(filepath.Join(dir, "Makefile"))
			if err != nil {
				t.Fatal(err)
			}

			for _, target := range []string{"fmt-check:", "security:", "lint:", "test:", "build:"} {
				if !strings.Contains(string(mk), target) {
					t.Errorf("lang %s: Makefile missing target %q", lang, target)
				}
			}

			ci, err := os.ReadFile(filepath.Join(dir, ".github", "workflows", "ci.yml"))
			if err != nil {
				t.Fatal(err)
			}

			for _, job := range []string{"pre-checks:", "format:", "lint:", "security:", "test:", "build:"} {
				if !strings.Contains(string(ci), job) {
					t.Errorf("lang %s: ci.yml missing gate job %q", lang, job)
				}
			}

			if lang == "go" && !strings.Contains(string(data), "demo") {
				t.Errorf("lang go: Makefile.lang was not rendered with the project name: %q", data)
			}

			dockerfile, err := os.ReadFile(filepath.Join(dir, "Dockerfile"))
			if err != nil {
				t.Fatal(err)
			}

			if lang == "go" && !strings.Contains(string(dockerfile), "demo") {
				t.Errorf("lang go: Dockerfile was not rendered with the project name")
			}

			if placeholderRe.Match(dockerfile) {
				t.Errorf("lang %s: Dockerfile has unresolved placeholders", lang)
			}

			if lang == "go" {
				info, err := os.Stat(filepath.Join(dir, "scripts", "lint-report.sh"))
				if err != nil {
					t.Fatal(err)
				}

				if info.Mode().Perm()&0o111 == 0 {
					t.Errorf("scripts/lint-report.sh lost its executable bit: %v", info.Mode())
				}
			}

			hook, err := os.Stat(filepath.Join(dir, "githooks", "pre-push"))
			if err != nil {
				t.Fatal(err)
			}
			if hook.Mode().Perm()&0o111 == 0 {
				t.Errorf("githooks/pre-push lost its executable bit: %v", hook.Mode())
			}

			for _, other := range []string{"go", "node", "python"} {
				if _, err := os.Stat(filepath.Join(dir, other)); err == nil {
					t.Errorf("lang %s: stage language directories must not be copied verbatim (found %s/)", lang, other)
				}
			}

			goRule := filepath.Join(dir, ".rules", "go-conventions.md")
			if lang == "go" {
				if _, err := os.Stat(goRule); err != nil {
					t.Errorf("lang go: expected the go language rule at %s: %v", goRule, err)
				}
			} else if _, err := os.Stat(goRule); err == nil {
				t.Errorf("lang %s: .rules/go-conventions.md must only be scaffolded for go projects", lang)
			}
		})
	}
}

func TestCicdWorkflowsRender(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "demo")

	vars := DefaultVars("demo", "github.com/me/demo", "go", "postgres")

	if err := New("demo", "go", "postgres", []string{"cicd"}, dir, vars, false, ""); err != nil {
		t.Fatal(err)
	}

	wf, err := os.ReadFile(filepath.Join(dir, ".github", "workflows", "docker.yml"))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(wf), "${{ github.repository }}") {
		t.Errorf("docker.yml lost its GitHub Actions expression:\n%s", wf)
	}

	if placeholderRe.Match(wf) {
		t.Errorf("docker.yml has unresolved placeholders:\n%s", wf)
	}
}

func TestDBs(t *testing.T) {
	dbs, err := DBs()
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"postgres", "mysql", "sqlite"} {
		if !contains(dbs, want) {
			t.Errorf("DBs() = %v, missing %s", dbs, want)
		}
	}
}

func TestDatabaseStageOverlay(t *testing.T) {
	for _, db := range []string{"postgres", "mysql", "sqlite"} {
		t.Run(db, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "demo")
			vars := DefaultVars("demo", "", "go", db)

			err := New("demo", "go", db, []string{"database"}, dir, vars, false, "")
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			atlas, err := os.ReadFile(filepath.Join(dir, "atlas."+db+".hcl"))
			if err != nil {
				t.Fatal(err)
			}

			dbEnv := strings.ToUpper(db)
			if db != "sqlite" && !strings.Contains(string(atlas), dbEnv+"_DATABASE_URL") {
				t.Errorf("db %s: atlas.%s.hcl does not read %s_Database_URL from env:\n%s", db, db, dbEnv, atlas)
			}

			if strings.Contains(string(atlas), "dev:dev@") {
				t.Errorf("db %s: atlas config must not embed credentials:\n%s", db, atlas)
			}

			envExample, err := os.ReadFile(filepath.Join(dir, ".env."+db+".example"))
			if err != nil {
				t.Fatal(err)
			}

			if !strings.Contains(string(envExample), dbEnv+"_DATABASE_URL=") &&
				!strings.Contains(string(envExample), dbEnv+"_STAGING_DATABASE_URL=") {
				t.Errorf("db %s: .env.%s.example missing a %s_*_DATABASE_URL entry", db, db, dbEnv)
			}

			if _, err := os.Stat(filepath.Join(dir, "migrations", "README.md")); err != nil {
				t.Errorf("db %s: migrations/README.md missing: %v", db, err)
			}

			for _, other := range []string{"postgres", "mysql", "sqlite"} {
				if other == db {
					continue
				}

				if _, err := os.Stat(filepath.Join(dir, other)); err == nil {
					t.Errorf("db %s: overlay directory %q must not be copied verbatim", db, other)
				}
			}
		})
	}
}

func TestMultipleDatabases(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "demo")
	vars := DefaultVars("demo", "", "go", "postgres,mysql")

	err := New("demo", "go", "postgres,mysql", []string{"database"}, dir, vars, false, "")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	for _, f := range []string{"atlas.postgres.hcl", "atlas.mysql.hcl", ".env.postgres.example", ".env.mysql.example", "migrations/README.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("multi-db: expected %s: %v", f, err)
		}
	}

	atlas, err := os.ReadFile(filepath.Join(dir, "atlas.mysql.hcl"))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(atlas), "MYSQL_DATABASE_URL") {
		t.Errorf("atlas.mysql.hcl was not rendered with DB=mysql:\n%s", atlas)
	}
}

func TestGolangciConfigSeverity(t *testing.T) {
	data, err := templatesFS.ReadFile("templates/quality/go/.golangci.yml")
	if err != nil {
		t.Fatal(err)
	}

	cfg := string(data)
	for _, want := range []string{"default: all", "default: warning", "severity: error", "severity: warning", "severity: info"} {
		if !strings.Contains(cfg, want) {
			t.Errorf(".golangci.yml missing %q", want)
		}
	}
}

func TestRender(t *testing.T) {
	got, err := Render("hello {{PROJECT}} ({{YEAR}})", Vars{"PROJECT": "demo", "YEAR": "2025"})
	if err != nil {
		t.Fatal(err)
	}

	if got != "hello demo (2025)" {
		t.Errorf("Render() = %q, want %q", got, "hello demo (2025)")
	}

	if _, err := Render("{{UNKNOWN}}", Vars{}); err == nil {
		t.Error("Render() with an unknown placeholder: want an error, got nil")
	}
}

func TestDefaultVars(t *testing.T) {
	v := DefaultVars("demo", "", "go", "postgres")
	if v["MODULE"] != "demo" {
		t.Errorf("MODULE = %q, want %q", v["MODULE"], "demo")
	}

	if v["IMAGE"] != "demo" {
		t.Errorf("IMAGE = %q, want %q", v["IMAGE"], "demo")
	}

	if v["PROJECT"] != "demo" || v["LANG"] != "go" || v["YEAR"] == "" {
		t.Errorf("DefaultVars() = %v", v)
	}

	v = DefaultVars("demo", "github.com/me/demo", "go", "postgres")
	if v["IMAGE"] != "ghcr.io/me/demo" {
		t.Errorf("IMAGE = %q, want %q", v["IMAGE"], "ghcr.io/me/demo")
	}
}

func contains(list []string, s string) bool {
	return slices.Contains(list, s)
}

func TestSkillsSymlinkedUnderVibeSkills(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home) // the ai stage installs user-level hooks into ~/.vibe

	vars := DefaultVars("demo", "", "go", "postgres")

	// With --tools-dir set, skills land in .vibe/skills (where Vibe loads project
	// skills from) as symlinks into the Tools repo.
	dir := filepath.Join(t.TempDir(), "demo")
	if err := New("demo", "go", "postgres", []string{"ai"}, dir, vars, false, "."); err != nil {
		t.Fatalf("New() with toolsDir error = %v", err)
	}
	link := filepath.Join(dir, ".vibe", "skills", "plan", "SKILL.md")
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatalf(".vibe/skills/plan/SKILL.md missing: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("%s is not a symlink (mode %v); want a symlink into the Tools repo", link, info.Mode())
	}
	target, err := os.Readlink(link)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(filepath.ToSlash(target), "templates/ai/.vibe/skills/plan/SKILL.md") {
		t.Errorf("symlink target = %q, want suffix templates/ai/.vibe/skills/plan/SKILL.md", target)
	}

	// User-level hooks are installed into ~/.vibe even with --tools-dir, and
	// never symlinked into the project.
	if _, err := os.Stat(filepath.Join(dir, ".vibe", "hooks", "user")); err == nil {
		t.Errorf("with toolsDir, project must not contain .vibe/hooks/user/")
	}
	if _, err := os.Stat(filepath.Join(home, ".vibe", "hooks", "guard_env.py")); err != nil {
		t.Errorf("with toolsDir, user hook script missing in ~/.vibe/hooks: %v", err)
	}

	// Without --tools-dir, skills are regular files under .vibe/skills.
	dir2 := filepath.Join(t.TempDir(), "demo")
	if err := New("demo", "go", "postgres", []string{"ai"}, dir2, vars, false, ""); err != nil {
		t.Fatalf("New() without toolsDir error = %v", err)
	}
	info2, err := os.Lstat(filepath.Join(dir2, ".vibe", "skills", "plan", "SKILL.md"))
	if err != nil {
		t.Fatalf(".vibe/skills/plan/SKILL.md missing without toolsDir: %v", err)
	}
	if info2.Mode()&os.ModeSymlink != 0 {
		t.Errorf("without toolsDir, .vibe/skills/plan/SKILL.md should be a regular file, got a symlink")
	}
}

func TestAIStageInstallsUserHooks(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := filepath.Join(t.TempDir(), "demo")
	vars := DefaultVars("demo", "", "go", "postgres")

	if err := New("demo", "go", "postgres", []string{"ai"}, dir, vars, false, ""); err != nil {
		t.Fatalf("New() error = %v", err)
	}

	// The guard script lands in the user-level hooks dir...
	script := filepath.Join(home, ".vibe", "hooks", "guard_env.py")
	data, err := os.ReadFile(script)
	if err != nil {
		t.Fatalf("user hook script missing: %v", err)
	}
	if !strings.Contains(string(data), "guard-env") {
		t.Errorf("guard_env.py does not look like the guard-env hook")
	}

	// ...its [[hooks]] block is merged into the user-level hooks.toml...
	hooksToml, err := os.ReadFile(filepath.Join(home, ".vibe", "hooks.toml"))
	if err != nil {
		t.Fatalf("user hooks.toml missing: %v", err)
	}
	if !strings.Contains(string(hooksToml), `name = "guard-env"`) {
		t.Errorf("user hooks.toml missing the guard-env hook:\n%s", hooksToml)
	}
	if !strings.Contains(string(hooksToml), "~/.vibe/hooks/guard_env.py") {
		t.Errorf("user hooks.toml must point at the user-level script:\n%s", hooksToml)
	}

	// ...and nothing user-level leaks into the project.
	if _, err := os.Stat(filepath.Join(dir, ".vibe", "hooks", "user")); err == nil {
		t.Errorf("project must not contain .vibe/hooks/user/")
	}
	projectHooks, err := os.ReadFile(filepath.Join(dir, ".vibe", "hooks.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(projectHooks), "guard-env") {
		t.Errorf("project hooks.toml must not contain the user-level guard-env hook:\n%s", projectHooks)
	}

	// Re-applying the stage merges instead of duplicating the hook.
	if err := Apply("ai", "go", "postgres", dir, vars, true, ""); err != nil {
		t.Fatalf("Apply(ai) error = %v", err)
	}
	hooksToml, err = os.ReadFile(filepath.Join(home, ".vibe", "hooks.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(hooksToml), `name = "guard-env"`) != 1 {
		t.Errorf("guard-env hook duplicated in user hooks.toml:\n%s", hooksToml)
	}
}

// stepAgentNames are the orchestrate step agents the ai stage must install
// under .vibe/agents/, one per step skill, named after the skill they run.
var stepAgentNames = []string{
	"project-spec", "setup-project", "feature-spec", "design", "plan",
	"implement", "verify", "help-debug", "commit", "pr",
}

func TestAIStageInstallsStepAgents(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home) // the ai stage installs user-level hooks into ~/.vibe

	dir := filepath.Join(t.TempDir(), "demo")
	vars := DefaultVars("demo", "", "go", "postgres")

	if err := New("demo", "go", "postgres", []string{"ai"}, dir, vars, false, ""); err != nil {
		t.Fatalf("New() error = %v", err)
	}

	for _, name := range stepAgentNames {
		p := filepath.Join(dir, ".vibe", "agents", name+".toml")
		data, err := os.ReadFile(p)
		if err != nil {
			t.Errorf("step agent missing: %s: %v", p, err)
			continue
		}
		if !strings.Contains(string(data), `agent_type = "subagent"`) {
			t.Errorf("%s: not a subagent profile", p)
		}
		if !strings.Contains(string(data), "description") {
			t.Errorf("%s: no description (the orchestrator delegates by description)", p)
		}
		if placeholderRe.Match(data) {
			t.Errorf("%s: unresolved placeholder (breaks --tools-dir symlink mode)", p)
		}
	}

	for _, f := range []string{".vibe/config.toml", ".vibe/hooks/guard_scope.py"} {
		data, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			t.Errorf("expected %s: %v", f, err)
			continue
		}
		if placeholderRe.Match(data) {
			t.Errorf("%s: unresolved placeholder", f)
		}
	}

	hooks, err := os.ReadFile(filepath.Join(dir, ".vibe", "hooks.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(hooks), `name = "scope-guard"`) {
		t.Errorf("project hooks.toml missing the scope-guard hook:\n%s", hooks)
	}
	if !strings.Contains(string(hooks), ".vibe/hooks/guard_scope.py") {
		t.Errorf("project hooks.toml must point at the project-level guard script:\n%s", hooks)
	}
}

func TestAIVibeTemplatesHaveNoPlaceholders(t *testing.T) {
	// Files under .vibe/ are symlinked raw into the project with --tools-dir,
	// so a {{PLACEHOLDER}} there would leak unresolved into every project.
	err := fs.WalkDir(templatesFS, "templates/ai/.vibe", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		data, rerr := templatesFS.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		if placeholderRe.Match(data) {
			t.Errorf("%s: placeholder in a .vibe template (symlinked raw with --tools-dir)", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAIConfigTomlNeverSymlinked(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	vars := DefaultVars("demo", "", "go", "postgres")

	dir := filepath.Join(t.TempDir(), "demo")
	if err := New("demo", "go", "postgres", []string{"ai"}, dir, vars, false, "."); err != nil {
		t.Fatalf("New() with toolsDir error = %v", err)
	}

	// Agent profiles are placeholder-free, so they symlink into the Tools repo.
	link := filepath.Join(dir, ".vibe", "agents", "verify.toml")
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatalf(".vibe/agents/verify.toml missing: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("%s is not a symlink; want a symlink into the Tools repo", link)
	}

	// config.toml is user-editable project config: always a regular file,
	// never a symlink into the shared Tools repo.
	cfg := filepath.Join(dir, ".vibe", "config.toml")
	info2, err := os.Lstat(cfg)
	if err != nil {
		t.Fatalf(".vibe/config.toml missing: %v", err)
	}
	if info2.Mode()&os.ModeSymlink != 0 {
		t.Errorf(".vibe/config.toml must not be a symlink (user-editable project config)")
	}
}
