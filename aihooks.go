package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	aiHooksDir       = ".hooks"
	aiHooksManifest  = "hooks.json"
	agentSettingsDir = ".claude"
	agentSettings    = "settings.json"
)

// ErrInvalidHooksManifest is returned when a hooks manifest has no "hooks" key.
var ErrInvalidHooksManifest = errors.New("tools: invalid hooks manifest")

// SetupAIHooks registers the AI hooks shipped in <dir>/.hooks/hooks.json into
// the agent's project settings (<dir>/.claude/settings.json), creating the
// settings file when needed and preserving its other keys. It is a no-op when
// the project has no hooks manifest.
func SetupAIHooks(dir string) error {
	hooks, err := readHooksManifest(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	return writeAgentSettings(dir, hooks)
}

func readHooksManifest(dir string) (any, error) {
	manifestPath := filepath.Join(dir, aiHooksDir, aiHooksManifest)

	data, err := os.ReadFile(manifestPath) // #nosec G304 -- path derives from the caller's project dir
	if err != nil {
		return nil, fmt.Errorf("tools: read %s: %w", manifestPath, err)
	}

	var manifest map[string]any

	err = json.Unmarshal(data, &manifest)
	if err != nil {
		return nil, fmt.Errorf("tools: parse %s: %w", manifestPath, err)
	}

	hooks, ok := manifest["hooks"]
	if !ok {
		return nil, fmt.Errorf("%w: %s has no %q key", ErrInvalidHooksManifest, manifestPath, "hooks")
	}

	return hooks, nil
}

func writeAgentSettings(dir string, hooks any) error {
	settingsPath := filepath.Join(dir, agentSettingsDir, agentSettings)
	settings := map[string]any{}

	existing, err := os.ReadFile(settingsPath) // #nosec G304 -- path derives from the caller's project dir
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("tools: read %s: %w", settingsPath, err)
	}

	if err == nil {
		err = json.Unmarshal(existing, &settings)
		if err != nil {
			return fmt.Errorf("tools: parse %s: %w", settingsPath, err)
		}
	}

	settings["hooks"] = hooks

	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("tools: encode %s: %w", settingsPath, err)
	}

	out = append(out, '\n')

	err = os.MkdirAll(filepath.Join(dir, agentSettingsDir), dirPerm)
	if err != nil {
		return fmt.Errorf("tools: mkdir %s: %w", agentSettingsDir, err)
	}

	err = os.WriteFile(settingsPath, out, defaultPerm) // #nosec G304 -- path derives from the caller's project dir
	if err != nil {
		return fmt.Errorf("tools: write %s: %w", settingsPath, err)
	}

	return nil
}
