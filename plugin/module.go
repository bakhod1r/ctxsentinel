package plugin

// This file implements the golangci-lint Module Plugin System, which is the
// recommended way to ship a custom linter. Unlike the -buildmode=plugin build
// in plugin.go, a module plugin is compiled into a static golangci-lint binary,
// so it does not have to match the host's Go and dependency versions.
//
// Users add ctxsentinel to .custom-gcl.yml and run "golangci-lint custom":
//
//	version: v2.6.0
//	plugins:
//	  - module: github.com/bakhod1r/ctxsentinel
//	    version: v0.1.0
//
// then enable it in .golangci.yml:
//
//	linters:
//	  settings:
//	    custom:
//	      ctxsentinel:
//	        type: module
//	        description: context.Context misuse checks
//	        settings:
//	          disable:
//	            - contexttodo

import (
	"fmt"
	"sort"
	"strings"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/all"
)

// Name is the linter name golangci-lint knows ctxsentinel by. The key under
// linters.settings.custom must match it.
const Name = "ctxsentinel"

func init() {
	register.Plugin(Name, NewLinterPlugin)
}

// Settings is the plugin's settings block from .golangci.yml. Rule slugs are
// the analyzer names, e.g. "contexttodo". Enable and Disable are mutually
// exclusive: an empty Settings runs every rule.
type Settings struct {
	// Enable restricts the run to the named rules.
	Enable []string `json:"enable"`

	// Disable removes the named rules from the full set.
	Disable []string `json:"disable"`
}

// linterPlugin is the register.LinterPlugin ctxsentinel returns.
type linterPlugin struct {
	analyzers []*analysis.Analyzer
}

// NewLinterPlugin builds the plugin from its golangci-lint settings. Unknown
// settings keys and unknown rule names are errors: a typo in a config file must
// not silently turn a rule off.
func NewLinterPlugin(rawSettings any) (register.LinterPlugin, error) {
	settings, err := register.DecodeSettings[Settings](rawSettings)
	if err != nil {
		return nil, err
	}
	analyzers, err := selectAnalyzers(all.Analyzers, settings)
	if err != nil {
		return nil, err
	}
	return &linterPlugin{analyzers: analyzers}, nil
}

// BuildAnalyzers returns the selected rules.
func (p *linterPlugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return p.analyzers, nil
}

// GetLoadMode requests type information: ctxsentinel detects context.Context by
// type, not by identifier name.
func (p *linterPlugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}

// selectAnalyzers applies settings to the full rule set.
func selectAnalyzers(analyzers []*analysis.Analyzer, settings Settings) ([]*analysis.Analyzer, error) {
	if len(settings.Enable) > 0 && len(settings.Disable) > 0 {
		return nil, fmt.Errorf("%s: enable and disable are mutually exclusive", Name)
	}

	known := make(map[string]*analysis.Analyzer, len(analyzers))
	for _, a := range analyzers {
		known[a.Name] = a
	}

	if len(settings.Enable) > 0 {
		selected := make([]*analysis.Analyzer, 0, len(settings.Enable))
		for _, name := range settings.Enable {
			a, ok := known[name]
			if !ok {
				return nil, unknownRuleError(name, analyzers)
			}
			selected = append(selected, a)
		}
		return selected, nil
	}

	disabled := make(map[string]bool, len(settings.Disable))
	for _, name := range settings.Disable {
		if _, ok := known[name]; !ok {
			return nil, unknownRuleError(name, analyzers)
		}
		disabled[name] = true
	}
	selected := make([]*analysis.Analyzer, 0, len(analyzers))
	for _, a := range analyzers {
		if !disabled[a.Name] {
			selected = append(selected, a)
		}
	}
	return selected, nil
}

// unknownRuleError names the rule and lists what is available.
func unknownRuleError(name string, analyzers []*analysis.Analyzer) error {
	names := make([]string, 0, len(analyzers))
	for _, a := range analyzers {
		names = append(names, a.Name)
	}
	sort.Strings(names)
	return fmt.Errorf("%s: unknown rule %q, want one of %s", Name, name, strings.Join(names, ", "))
}
