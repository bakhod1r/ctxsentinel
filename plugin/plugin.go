// Package plugin exposes the ctxsentinel analyzers to golangci-lint.
//
// Build it as a golangci-lint plugin and reference it from .golangci.yml:
//
//	go build -buildmode=plugin -o ctxsentinel.so ./plugin
//
//	linters-settings:
//	  custom:
//	    ctxsentinel:
//	      path: ctxsentinel.so
//	      description: context.Context misuse checks
//	      original-url: github.com/bakhod1r/ctxsentinel
package plugin

import (
	"golang.org/x/tools/go/analysis"

	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/all"
)

// New is the golangci-lint plugin entry point. Settings are accepted and
// ignored: rules are selected through golangci-lint's own enable/disable
// configuration.
func New(any) ([]*analysis.Analyzer, error) {
	return all.Analyzers, nil
}

// AnalyzerPlugin is the legacy golangci-lint plugin symbol, kept so older
// golangci-lint versions can load the same build.
var AnalyzerPlugin analyzerPlugin

type analyzerPlugin struct{}

func (analyzerPlugin) GetAnalyzers() []*analysis.Analyzer {
	return all.Analyzers
}
