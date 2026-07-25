package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bakhod1r/ctxsentinel/pkg/config"
)

func TestUnreadableConfigIsAnError(t *testing.T) {
	// A directory where the config file is expected cannot be read as a file,
	// and that is a real error rather than "no config".
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, config.FileName), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(dir); err == nil {
		t.Fatal("Load: want error for an unreadable config, got nil")
	}
}

func TestLayerOfWithoutConfigDirectory(t *testing.T) {
	// A Config assembled in memory has no directory, so paths are matched as
	// given.
	cfg := &config.Config{Layers: map[config.Layer][]string{
		config.LayerService: {"internal/service/**"},
	}}
	if got := cfg.LayerOf("internal/service/user.go"); got != config.LayerService {
		t.Errorf("LayerOf = %q, want %q", got, config.LayerService)
	}
}

func TestLayerOfOutsideConfigDirectory(t *testing.T) {
	dir := writeConfig(t, sample)
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	// A file from another tree cannot be made relative to the config, and
	// must not accidentally match.
	if got := cfg.LayerOf(filepath.Join(t.TempDir(), "internal", "service", "user.go")); got != config.LayerUnknown {
		t.Errorf("LayerOf outside the config tree = %q, want LayerUnknown", got)
	}
}

func TestPatternMatching(t *testing.T) {
	dir := writeConfig(t, `layers:
  handler:
    - "**/handler/*.go"
  service:
    - "internal/**/service/**"
  repository:
    - "**"
`)
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]config.Layer{
		"api/v1/handler/user.go":             config.LayerHandler,
		"internal/billing/service/charge.go": config.LayerService,
		// "**" also matches zero segments.
		"internal/service/charge.go": config.LayerService,
		"anything/else.go":           config.LayerRepository,
	}
	for rel, want := range cases {
		if got := cfg.LayerOf(filepath.Join(dir, rel)); got != want {
			t.Errorf("LayerOf(%s) = %q, want %q", rel, got, want)
		}
	}
}
