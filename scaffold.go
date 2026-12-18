// Package tools renders the embedded templates/ tree into new projects.
package tools

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed all:templates
var templatesFS embed.FS

const (
	templatesRoot  = "templates"
	stageBootstrap = "bootstrap"
	defaultPerm    = 0o644
	configPerm     = 0o600
	execPerm       = 0o755
	dirPerm        = 0o750

	// userHooksPrefix marks template files under templates/<stage>/.vibe/hooks/user/
	// as user-level hooks: they are installed into ~/.vibe instead of the project.
	userHooksPrefix = ".vibe/hooks/user/"

	projectHooksHeader = "# Mistral Vibe Code CLI hooks for this repo.\n" +
		"# Docs: https://docs.mistral.ai/vibe/code/cli/hooks\n" +
		"# Loaded only when this directory is a trusted folder.\n\n"

	userHooksHeader = "# Mistral Vibe Code CLI user-level hooks (~/.vibe/hooks.toml).\n" +
		"# Docs: https://docs.mistral.ai/vibe/code/cli/hooks\n" +
		"# Installed by the Tools scaffold; shared by every trusted project.\n\n"
)

var (
	placeholderRe = regexp.MustCompile(`\{\{[A-Z0-9_]+\}\}`)

	// ErrUnknownStage is returned when a stage does not exist under templates/.
	ErrUnknownStage = errors.New("tools: unknown stage")
	// ErrUnknownLanguage is returned when a language has no bootstrap template.
	ErrUnknownLanguage = errors.New("tools: unknown language")
	// ErrBootstrapViaNew is returned when Apply is called with the bootstrap stage.
	ErrBootstrapViaNew = errors.New("tools: the bootstrap stage is only available via New")
	// ErrUnresolvedPlaceholder is returned when a template keeps a {{PLACEHOLDER}}.
	ErrUnresolvedPlaceholder = errors.New("tools: unresolved placeholder")
	// ErrTargetExists is returned when a file would be overwritten without force.
	ErrTargetExists = errors.New("tools: file already exists (use force to overwrite)")
	// ErrTargetNotEmpty is returned when the target directory is not empty.
	ErrTargetNotEmpty = errors.New("tools: directory is not empty (use force to overwrite)")
)

// shouldSymlink returns true if the path is under .vibe/ (hooks and .vibe/skills),
// .hooks/, .skills/, or .rules/ and toolsDir is set.
func shouldSymlink(path, toolsDir string) bool {
	if toolsDir == "" {
		return false
	}

	// .vibe/config.toml is user-editable project config: always render it as
	// a regular file, never symlink it into the shared Tools repo.
	if path == ".vibe/config.toml" || strings.HasSuffix(path, "/.vibe/config.toml") {
		return false
	}

	// Check if path starts with or contains .vibe/, .hooks/, .skills/, or .rules/
	for _, prefix := range []string{".vibe/", ".hooks/", ".skills/", ".rules/"} {
		if strings.HasPrefix(path, prefix) || strings.Contains(path, "/"+prefix) {
			return true
		}
	}

	return false
}

// Vars holds the values substituted into {{PLACEHOLDER}}s.
type Vars map[string]string

// DefaultVars returns the standard variables for a project. module defaults
// to the project name when empty. IMAGE is the container image reference:
// ghcr.io/<owner>/<repo> when module is a github.com path, else the project
// name (for local builds).
func DefaultVars(project, module, lang, database string) Vars {
	if module == "" {
		module = project
	}

	dbName := database
	if i := strings.Index(dbName, ","); i >= 0 {
		dbName = dbName[:i]
	}

	if dbName == "" {
		dbName = "postgres"
	}

	image := project

	if rest, ok := strings.CutPrefix(module, "github.com/"); ok {
		image = "ghcr.io/" + rest
	}

	return Vars{
		"PROJECT": project,
		"MODULE":  module,
		"LANG":    lang,
		"DB":      dbName,
		"DBENV":   strings.ToUpper(dbName),
		"YEAR":    strconv.Itoa(time.Now().Year()),
		"IMAGE":   image,
	}
}

// Stages lists the template stages available under templates/.
func Stages() ([]string, error) {
	return subdirs(templatesRoot)
}

// Langs lists the languages available for the bootstrap stage. The "common"
// directory holds language-independent files and is not a language.
func Langs() ([]string, error) {
	dirs, err := subdirs(templatesRoot + "/" + stageBootstrap)
	if err != nil {
		return nil, err
	}

	langs := make([]string, 0, len(dirs))

	for _, d := range dirs {
		if d != "common" {
			langs = append(langs, d)
		}
	}

	return langs, nil
}

// DBs lists the databases available as overlays of the database stage: the
// top-level subdirectories of templates/database that contain an atlas.hcl.
// It returns nil when the stage does not exist.
func DBs() ([]string, error) {
	root := templatesRoot + "/database"

	dirs, err := subdirs(root)
	if err != nil {
		return nil, nil //nolint:nilerr // no database stage means no overlays
	}

	var dbs []string

	for _, name := range dirs {
		entries, err := templatesFS.ReadDir(root + "/" + name)
		if err != nil {
			continue
		}

		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "atlas.") && strings.HasSuffix(e.Name(), ".hcl") {
				dbs = append(dbs, name)

				break
			}
		}
	}

	return dbs, nil
}

// New scaffolds a new project: the bootstrap template for lang plus any
// extra stages, rendered into dir (default: ./<project>). It refuses to
// write into a non-empty directory unless force is true.
func New(project, lang, database string, stages []string, dir string, vars Vars, force bool, toolsDir string) error {
	if dir == "" {
		dir = project
	}

	err := checkTarget(dir, force)
	if err != nil {
		return err
	}

	all := []string{stageBootstrap}

	for _, s := range stages {
		if s != stageBootstrap {
			all = append(all, s)
		}
	}

	for _, stage := range all {
		err = copyStage(stage, lang, database, dir, vars, force, toolsDir)
		if err != nil {
			return err
		}
	}

	return nil
}

// Apply renders a single stage into an existing project directory. The
// bootstrap stage is only available through New.
func Apply(stage, lang, database, dir string, vars Vars, force bool, toolsDir string) error {
	if stage == stageBootstrap {
		return ErrBootstrapViaNew
	}

	return copyStage(stage, lang, database, dir, vars, force, toolsDir)
}

// Render replaces every {{KEY}} in s with vars[KEY]. It returns an error if
// a placeholder is left unresolved.
func Render(s string, vars Vars) (string, error) {
	out := placeholderRe.ReplaceAllStringFunc(s, func(p string) string {
		if v, ok := vars[p[2:len(p)-2]]; ok {
			return v
		}

		return p
	})

	if left := placeholderRe.FindString(out); left != "" {
		return "", fmt.Errorf("%w: %s", ErrUnresolvedPlaceholder, left)
	}

	return out, nil
}

func copyStage(stage, lang, database, dir string, vars Vars, force bool, toolsDir string) error {
	if stage == stageBootstrap {
		return copyBootstrap(lang, dir, vars, force)
	}

	return copyOtherStage(stage, lang, database, dir, vars, force, toolsDir)
}

func copyBootstrap(lang, dir string, vars Vars, force bool) error {
	common := templatesRoot + "/" + stageBootstrap + "/common"

	_, commonErr := templatesFS.ReadDir(common)
	if commonErr == nil {
		err := copyTree(common, dir, vars, force, nil, "")
		if err != nil {
			return err
		}
	}

	base := templatesRoot + "/" + stageBootstrap + "/" + lang

	_, err := templatesFS.ReadDir(base)
	if err != nil {
		return fmt.Errorf("%w %q for stage %q", ErrUnknownLanguage, lang, stageBootstrap)
	}

	return copyTree(base, dir, vars, force, nil, "")
}

func copyOtherStage(stage, lang, database, dir string, vars Vars, force bool, toolsDir string) error {
	base := templatesRoot + "/" + stage

	_, err := templatesFS.ReadDir(base)
	if err != nil {
		return fmt.Errorf("%w %q", ErrUnknownStage, stage)
	}

	skip, err := overlayDirs()
	if err != nil {
		return err
	}

	err = copyTree(base, dir, vars, force, skip, toolsDir)
	if err != nil {
		return err
	}

	overlays := []string{lang}
	if database != "" {
		overlays = append(overlays, strings.Split(database, ",")...)
	}

	for idx, overlayName := range overlays {
		if overlayName == "" {
			continue
		}

		overlay := base + "/" + overlayName

		_, overlayErr := templatesFS.ReadDir(overlay)
		if overlayErr != nil {
			continue
		}

		overlayVars := vars
		if idx > 0 {
			overlayVars = maps.Clone(vars)
			overlayVars["DB"] = overlayName
			overlayVars["DBENV"] = strings.ToUpper(overlayName)
		}

		err = copyTree(overlay, dir, overlayVars, force, nil, toolsDir)
		if err != nil {
			return err
		}
	}

	return nil
}

// overlayDirs returns the top-level stage subdirectories that are overlays
// (languages and databases) rather than content.
func overlayDirs() (map[string]bool, error) {
	langs, err := Langs()
	if err != nil {
		return nil, err
	}

	dbs, err := DBs()
	if err != nil {
		return nil, err
	}

	skip := make(map[string]bool, len(langs)+len(dbs))

	for _, l := range langs {
		skip[l] = true
	}

	for _, d := range dbs {
		skip[d] = true
	}

	return skip, nil
}

func copyTree(base, dir string, vars Vars, force bool, skipLangs map[string]bool, toolsDir string) error {
	walk := func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() && skipLangs[entry.Name()] && path == base+"/"+entry.Name() {
			return fs.SkipDir
		}

		return copyEntry(base, dir, path, entry, vars, force, toolsDir)
	}

	err := fs.WalkDir(templatesFS, base, walk)
	if err != nil {
		return fmt.Errorf("tools: walk %s: %w", base, err)
	}

	return nil
}

// mergeHooksToml merges template hooks into an existing hooks.toml file.
// If the target file doesn't exist, it creates it with the template content.
// If it exists, hooks with the same name are replaced, new hooks are appended.
func mergeHooksToml(targetPath, templateContent, header string, _ bool) error {
	// If target doesn't exist, just write the template content
	_, err := os.Stat(targetPath)
	if os.IsNotExist(err) {
		err = os.WriteFile(targetPath, []byte(templateContent), configPerm)
		if err != nil {
			return fmt.Errorf("tools: write %s: %w", targetPath, err)
		}

		return nil
	}

	// Read existing content
	existing, err := os.ReadFile(targetPath) // #nosec G304 -- targetPath is the project's own hooks.toml
	if err != nil {
		return fmt.Errorf("tools: read %s: %w", targetPath, err)
	}

	// Parse existing hooks (simple TOML parser for [[hooks]] blocks)
	existingHooks := parseHooksBlocks(string(existing))

	templateHooks := parseHooksBlocks(templateContent)

	// Merge: replace hooks with same name, keep others
	merged := make(map[string]string)

	var order []string

	for _, hookBlock := range existingHooks {
		name := extractHookName(hookBlock)
		merged[name] = hookBlock

		order = append(order, name)
	}

	for _, hookBlock := range templateHooks {
		name := extractHookName(hookBlock)

		if _, exists := merged[name]; !exists {
			order = append(order, name)
		}

		merged[name] = hookBlock // replace or add
	}

	// Rebuild the file
	var builder strings.Builder

	builder.WriteString(header)

	for _, name := range order {
		builder.WriteString(merged[name])
		builder.WriteString("\n")
	}

	err = os.WriteFile(targetPath, []byte(builder.String()), configPerm)
	if err != nil {
		return fmt.Errorf("tools: write %s: %w", targetPath, err)
	}

	return nil
}

// parseHooksBlocks splits TOML content into individual [[hooks]] blocks.
func parseHooksBlocks(content string) []string {
	var blocks []string

	lines := strings.Split(content, "\n")

	var current strings.Builder

	inBlock := false

	for _, line := range lines {
		if strings.HasPrefix(line, "[[hooks]]") {
			if inBlock && current.Len() > 0 {
				blocks = append(blocks, current.String())
				current.Reset()
			}

			inBlock = true
		}

		if inBlock {
			current.WriteString(line + "\n")
		}
	}

	if inBlock && current.Len() > 0 {
		blocks = append(blocks, current.String())
	}

	return blocks
}

// extractHookName extracts the name field from a hook block.
func extractHookName(block string) string {
	for _, line := range strings.Split(block, "\n") {
		if rest, ok := strings.CutPrefix(line, "name = "); ok {
			return strings.Trim(rest, "\"")
		}
	}

	return ""
}

// isUserHook reports whether name lives under the user-hooks prefix.
func isUserHook(name string) bool {
	trimmed := strings.TrimSuffix(userHooksPrefix, "/")

	return name == trimmed || strings.HasPrefix(name, userHooksPrefix)
}

func copyEntry(base, dir, path string, entry fs.DirEntry, vars Vars, force bool, toolsDir string) error {
	rel, err := filepath.Rel(base, path)
	if err != nil {
		return fmt.Errorf("tools: resolve %s: %w", path, err)
	}

	if rel == "." {
		return nil
	}

	name, err := Render(rel, vars)
	if err != nil {
		return fmt.Errorf("tools: %s: %w", path, err)
	}

	name = strings.TrimSuffix(name, ".tmpl")

	// User-level hooks (templates/<stage>/.vibe/hooks/user/) are installed into
	// ~/.vibe instead of the project, and never symlinked.
	if isUserHook(name) {
		return installUserHook(name, path, entry, vars)
	}

	target := filepath.Join(dir, filepath.FromSlash(name))

	// Special handling for .vibe/hooks.toml: merge instead of overwrite
	if !entry.IsDir() && name == ".vibe/hooks.toml" {
		return copyHooksToml(target, path, vars, force)
	}

	// Check if we should create a symlink for this file
	if !entry.IsDir() && shouldSymlink(name, toolsDir) {
		return symlinkEntry(base, rel, target, force, toolsDir)
	}

	if entry.IsDir() {
		return makeDir(target)
	}

	return writeEntry(target, path, name, vars, force)
}

// copyHooksToml renders the .vibe/hooks.toml template and merges it into target.
func copyHooksToml(target, path string, vars Vars, force bool) error {
	content, err := renderTemplate(path, vars)
	if err != nil {
		return err
	}

	err = makeDir(filepath.Dir(target))
	if err != nil {
		return err
	}

	return mergeHooksToml(target, content, projectHooksHeader, force)
}

// symlinkEntry links target to the corresponding template file in the Tools repo.
func symlinkEntry(base, rel, target string, force bool, toolsDir string) error {
	// Resolve the symlink target
	linkTarget := filepath.Join(toolsDir, "templates", filepath.Base(base), filepath.FromSlash(rel))

	// Create parent directory if needed
	err := makeDir(filepath.Dir(target))
	if err != nil {
		return err
	}

	// Remove existing file/dir if force is true
	if force {
		err = os.RemoveAll(target)
		if err != nil {
			return fmt.Errorf("tools: remove %s: %w", target, err)
		}
	}

	// Create the symlink
	err = os.Symlink(linkTarget, target)
	if err != nil {
		return fmt.Errorf("tools: symlink %s -> %s: %w", target, linkTarget, err)
	}

	return nil
}

// writeEntry renders a template file and writes it to target.
func writeEntry(target, path, name string, vars Vars, force bool) error {
	err := targetExists(target, force)
	if err != nil {
		return err
	}

	// Remove existing file if force is true to ensure correct permissions are applied
	// (os.WriteFile preserves existing file permissions on some systems)
	if force {
		err = os.Remove(target)
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("tools: remove existing file %s: %w", target, err)
		}
	}

	content, err := renderTemplate(path, vars)
	if err != nil {
		return err
	}

	err = makeDir(filepath.Dir(target))
	if err != nil {
		return err
	}

	return writeFile(target, content, filePerm(name))
}

// installUserHook renders a template file from the user-hooks subfolder into
// the user's Vibe config: scripts land in ~/.vibe/hooks/, and a hooks.toml
// snippet is merged into ~/.vibe/hooks.toml.
func installUserHook(name, path string, entry fs.DirEntry, vars Vars) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("tools: resolve home dir for user hooks: %w", err)
	}

	rel := strings.TrimPrefix(name, userHooksPrefix)

	if entry.IsDir() {
		return makeDir(filepath.Join(home, ".vibe", "hooks", filepath.FromSlash(rel)))
	}

	content, err := renderTemplate(path, vars)
	if err != nil {
		return err
	}

	if rel == "hooks.toml" {
		return mergeHooksToml(filepath.Join(home, ".vibe", "hooks.toml"), content, userHooksHeader, false)
	}

	target := filepath.Join(home, ".vibe", "hooks", filepath.FromSlash(rel))

	err = makeDir(filepath.Dir(target))
	if err != nil {
		return err
	}

	return writeFile(target, content, filePerm(name))
}

func makeDir(target string) error {
	err := os.MkdirAll(target, dirPerm)
	if err != nil {
		return fmt.Errorf("tools: mkdir %s: %w", target, err)
	}

	return nil
}

func filePerm(name string) fs.FileMode {
	if strings.HasSuffix(name, ".sh") || strings.Contains(name, "/githooks/") || strings.HasPrefix(name, "githooks/") {
		return execPerm
	}

	return defaultPerm
}

func writeFile(target, content string, perm fs.FileMode) error {
	err := os.WriteFile(target, []byte(content), perm) // #nosec G304 -- target derives from embedded template names
	if err != nil {
		return fmt.Errorf("tools: write %s: %w", target, err)
	}

	return nil
}

func renderTemplate(path string, vars Vars) (string, error) {
	data, err := templatesFS.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("tools: read template %s: %w", path, err)
	}

	content, err := Render(string(data), vars)
	if err != nil {
		return "", fmt.Errorf("tools: %s: %w", path, err)
	}

	return content, nil
}

func targetExists(target string, force bool) error {
	if force {
		return nil
	}

	_, err := os.Stat(target) // #nosec G304 -- target derives from embedded template names
	if err == nil {
		return fmt.Errorf("%w: %s", ErrTargetExists, target)
	}

	return nil
}

func checkTarget(dir string, force bool) error {
	if force {
		return nil
	}

	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("tools: read dir %s: %w", dir, err)
	}

	if len(entries) > 0 {
		return fmt.Errorf("%w: %s", ErrTargetNotEmpty, dir)
	}

	return nil
}

func subdirs(root string) ([]string, error) {
	entries, err := templatesFS.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("tools: read templates %s: %w", root, err)
	}

	var dirs []string

	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}

	sort.Strings(dirs)

	return dirs, nil
}
