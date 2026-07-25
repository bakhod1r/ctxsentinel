package plugin_test

import (
	"strings"
	"testing"

	"github.com/golangci/plugin-module-register/register"

	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/all"
	"github.com/bakhod1r/ctxsentinel/plugin"
)

// build constructs the plugin and returns its analyzer names.
func build(t *testing.T, settings any) []string {
	t.Helper()
	p, err := plugin.NewLinterPlugin(settings)
	if err != nil {
		t.Fatalf("NewLinterPlugin(%v): %v", settings, err)
	}
	analyzers, err := p.BuildAnalyzers()
	if err != nil {
		t.Fatalf("BuildAnalyzers: %v", err)
	}
	names := make([]string, 0, len(analyzers))
	for _, a := range analyzers {
		names = append(names, a.Name)
	}
	return names
}

func TestPluginRegistered(t *testing.T) {
	if _, err := register.GetPlugin(plugin.Name); err != nil {
		t.Fatalf("GetPlugin(%q): %v", plugin.Name, err)
	}
}

func TestLoadModeIsTypesInfo(t *testing.T) {
	p, err := plugin.NewLinterPlugin(nil)
	if err != nil {
		t.Fatalf("NewLinterPlugin: %v", err)
	}
	if got := p.GetLoadMode(); got != register.LoadModeTypesInfo {
		t.Errorf("GetLoadMode() = %q, want %q", got, register.LoadModeTypesInfo)
	}
}

func TestEmptySettingsRunsEveryRule(t *testing.T) {
	for _, settings := range []any{nil, map[string]any{}} {
		if got := build(t, settings); len(got) != len(all.Analyzers) {
			t.Errorf("settings %v: got %d analyzers, want %d", settings, len(got), len(all.Analyzers))
		}
	}
}

func TestEnableSelectsOnlyNamedRules(t *testing.T) {
	got := build(t, map[string]any{"enable": []string{"contexttodo", "httpnodeadline"}})
	want := []string{"contexttodo", "httpnodeadline"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDisableRemovesNamedRules(t *testing.T) {
	got := build(t, map[string]any{"disable": []string{"contexttodo"}})
	if len(got) != len(all.Analyzers)-1 {
		t.Fatalf("got %d analyzers, want %d", len(got), len(all.Analyzers)-1)
	}
	for _, name := range got {
		if name == "contexttodo" {
			t.Error("contexttodo was not disabled")
		}
	}
}

func TestSettingsErrors(t *testing.T) {
	tests := map[string]struct {
		settings any
		wantErr  string
	}{
		"unknown key": {
			settings: map[string]any{"enabel": []string{"contexttodo"}},
			wantErr:  "enabel",
		},
		"unknown rule in enable": {
			settings: map[string]any{"enable": []string{"contexttodoo"}},
			wantErr:  `unknown rule "contexttodoo"`,
		},
		"unknown rule in disable": {
			settings: map[string]any{"disable": []string{"nosuchrule"}},
			wantErr:  `unknown rule "nosuchrule"`,
		},
		"enable and disable together": {
			settings: map[string]any{"enable": []string{"httpnodeadline"}, "disable": []string{"contexttodo"}},
			wantErr:  "mutually exclusive",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := plugin.NewLinterPlugin(test.settings)
			if err == nil {
				t.Fatalf("NewLinterPlugin(%v) = nil error, want error containing %q", test.settings, test.wantErr)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("error %q does not contain %q", err, test.wantErr)
			}
		})
	}
}
