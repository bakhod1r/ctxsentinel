package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bakhod1r/ctxsentinel/pkg/config"
)

const sample = `layers:
  handler:
    - "internal/http/**"
  service:
    - "internal/service/**"
  repository:
    - "internal/repo/**"
    - "internal/store/*.go"
`

// writeConfig puts a ctxsentinel.yaml holding data in a fresh directory.
func writeConfig(t *testing.T, data string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadMissingFile(t *testing.T) {
	cfg, err := config.Load(t.TempDir())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Configured() {
		t.Error("Configured() = true with no config file, want false")
	}
	if got := cfg.LayerOf("internal/service/user.go"); got != config.LayerUnknown {
		t.Errorf("LayerOf = %q, want LayerUnknown without config", got)
	}
}

func TestLoadFromAncestor(t *testing.T) {
	dir := writeConfig(t, sample)
	nested := filepath.Join(dir, "internal", "service")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(nested)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.Configured() {
		t.Fatal("Configured() = false, want true")
	}

	cases := map[string]config.Layer{
		filepath.Join(dir, "internal/http/handler.go"):       config.LayerHandler,
		filepath.Join(dir, "internal/http/v2/handler.go"):    config.LayerHandler,
		filepath.Join(dir, "internal/service/user.go"):       config.LayerService,
		filepath.Join(dir, "internal/repo/user/postgres.go"): config.LayerRepository,
		filepath.Join(dir, "internal/store/user.go"):         config.LayerRepository,
		filepath.Join(dir, "internal/store/nested/user.go"):  config.LayerUnknown,
		filepath.Join(dir, "cmd/api/main.go"):                config.LayerUnknown,
		filepath.Join(dir, "internal/servicename/helper.go"): config.LayerUnknown,
	}
	for file, want := range cases {
		if got := cfg.LayerOf(file); got != want {
			t.Errorf("LayerOf(%s) = %q, want %q", file, got, want)
		}
	}
}

func TestUnknownLayerRejected(t *testing.T) {
	dir := writeConfig(t, "layers:\n  controller:\n    - \"internal/**\"\n")
	if _, err := config.Load(dir); err == nil {
		t.Fatal("Load: want error for unknown layer, got nil")
	}
}

func TestMalformedYAML(t *testing.T) {
	dir := writeConfig(t, "layers: [unbalanced\n")
	if _, err := config.Load(dir); err == nil {
		t.Fatal("Load: want parse error, got nil")
	}
}

func TestNilConfigIsSafe(t *testing.T) {
	var cfg *config.Config
	if cfg.Configured() {
		t.Error("(*Config)(nil).Configured() = true, want false")
	}
	if got := cfg.LayerOf("any.go"); got != config.LayerUnknown {
		t.Errorf("(*Config)(nil).LayerOf = %q, want LayerUnknown", got)
	}
}
