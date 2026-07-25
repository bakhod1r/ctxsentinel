package all_test

import (
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/all"
)

// TestValid catches malformed analyzers — duplicate names, bad flag sets,
// missing docs — before they reach the command or the plugin.
func TestValid(t *testing.T) {
	if err := analysis.Validate(all.Analyzers); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestNamesAreRuleSlugs(t *testing.T) {
	for _, a := range all.Analyzers {
		for _, r := range a.Name {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
				t.Errorf("analyzer name %q: want lowercase letters and digits only", a.Name)
				break
			}
		}
		if a.Doc == "" {
			t.Errorf("analyzer %q has no Doc", a.Name)
		}
	}
}
