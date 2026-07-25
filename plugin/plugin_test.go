package plugin_test

import (
	"testing"

	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/all"
	"github.com/bakhod1r/ctxsentinel/plugin"
)

func TestNew(t *testing.T) {
	analyzers, err := plugin.New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if len(analyzers) != len(all.Analyzers) {
		t.Errorf("New returned %d analyzers, want %d", len(analyzers), len(all.Analyzers))
	}
}

func TestAnalyzerPluginSymbol(t *testing.T) {
	if got := len(plugin.AnalyzerPlugin.GetAnalyzers()); got != len(all.Analyzers) {
		t.Errorf("GetAnalyzers returned %d analyzers, want %d", got, len(all.Analyzers))
	}
}
