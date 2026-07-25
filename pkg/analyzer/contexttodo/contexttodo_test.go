package contexttodo_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/contexttodo"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), contexttodo.Analyzer, "a")
}
