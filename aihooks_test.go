package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSetupAIHooks(t *testing.T) {
	dir := t.TempDir()

	manifest := `{"hooks":{"Notification":[{"matcher":"","hooks":[{"type":"command","command":"$CLAUDE_PROJECT_DIR/.hooks/notify.sh"}]}]}}`

	err := os.MkdirAll(filepath.Join(dir, ".hooks"), dirPerm)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(dir, ".hooks", "hooks.json"), []byte(manifest), defaultPerm)
	if err != nil {
		t.Fatal(err)
	}

	err = SetupAIHooks(dir)
	if err != nil {
		t.Fatalf("SetupAIHooks() error = %v", err)
	}

	settingsPath := filepath.Join(dir, ".claude", "settings.json")

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("settings.json not created: %v", err)
	}

	var settings map[string]any

	err = json.Unmarshal(data, &settings)
	if err != nil {
		t.Fatalf("settings.json is not valid JSON: %v", err)
	}

	if _, ok := settings["hooks"]; !ok {
		t.Errorf("settings.json has no hooks key: %s", data)
	}

	// Existing settings must be preserved and the merge must be idempotent.
	err = os.WriteFile(settingsPath, []byte(`{"permissions":{"allow":["Bash"]}}`), defaultPerm)
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		err = SetupAIHooks(dir)
		if err != nil {
			t.Fatalf("SetupAIHooks() re-run error = %v", err)
		}
	}

	data, err = os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}

	err = json.Unmarshal(data, &settings)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := settings["hooks"]; !ok {
		t.Errorf("hooks key lost after re-run: %s", data)
	}

	perms, ok := settings["permissions"].(map[string]any)
	if !ok {
		t.Fatalf("existing permissions key clobbered: %s", data)
	}

	if _, ok := perms["allow"]; !ok {
		t.Errorf("existing permissions.allow clobbered: %s", data)
	}
}

func TestSetupAIHooksNoManifest(t *testing.T) {
	dir := t.TempDir()

	err := SetupAIHooks(dir)
	if err != nil {
		t.Fatalf("SetupAIHooks() without manifest error = %v, want nil", err)
	}

	if _, err := os.Stat(filepath.Join(dir, ".claude", "settings.json")); !os.IsNotExist(err) {
		t.Errorf("settings.json created without a hooks manifest: %v", err)
	}
}
