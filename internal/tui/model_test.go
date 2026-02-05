package tui

import (
	"os"
	"strings"
	"testing"

	"solana-pump-bot/internal/config"
)

func TestNeonFooterHotkeys(t *testing.T) {
	// 1. Create temporary config file
	tmpConfig, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp config: %v", err)
	}
	defer os.Remove(tmpConfig.Name())

	// Write minimal config
	configContent := `
wallet:
  private_key_env: "TEST_KEY"
trading:
  min_entry_percent: 10
`
	if _, err := tmpConfig.Write([]byte(configContent)); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}
	tmpConfig.Close()

	// 2. Initialize Config Manager
	cfg, err := config.NewManager(tmpConfig.Name())
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}

	// 3. Initialize Model with Neon Mode (UIMode=4)
	// We force UIMode by ignoring the NewModel default logic (which reads env)
	// or by setting the env var. Let's set the env var for safety.
	os.Setenv("UI_MODE", "4")
	defer os.Unsetenv("UI_MODE")

	model := NewModel(cfg)
	model.Width = 100
	model.Height = 30
	model.UIMode = 4 // Ensure it's 4 regardless of NewModel logic

	// 4. Render View
	output := model.View()

	// 5. Verify Output
	// We check for the presence of specific hotkey strings.
	// Note: output contains ANSI codes.
	// We look for the raw text patterns like "[C]fg", "[P]ause"

	expectedKeys := []string{
		"[C]fg",
		"[P]ause",
		"[S]ell",
		"[T]heme",
		"[TAB]Focus",
		"[↑↓]Scroll",
		"[Q]uit",
	}

	for _, key := range expectedKeys {
		if !strings.Contains(output, key) {
			t.Errorf("Expected output to contain hotkey '%s', but it was missing.\nOutput snippet:\n%s", key, output[len(output)-300:])
		}
	}
}
