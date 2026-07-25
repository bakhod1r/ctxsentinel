package typedcontextkey_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/typedcontextkey"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), typedcontextkey.Analyzer, "a")
}
