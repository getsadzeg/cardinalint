// Package plugin registers cardinalint as a golangci-lint v2 module plugin.
//
// .custom-gcl.yml:
//
//	version: v2.15.0
//	plugins:
//	  - module: github.com/getsadzeg/cardinalint
//	    import: github.com/getsadzeg/cardinalint/plugin
//	    version: latest
//
// .golangci.yml:
//
//	linters:
//	  enable:
//	    - cardinalint
//	  settings:
//	    custom:
//	      cardinalint:
//	        type: module
//	        settings:
//	          sinks:
//	            - example.com/app/metrics.Recorder.Observe:1
package plugin

import (
	"fmt"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/getsadzeg/cardinalint"
)

func init() { register.Plugin("cardinalint", New) }

// Settings are the plugin settings in .golangci.yml.
type Settings struct {
	// Sinks are wrapper sinks in the -sinks entry format:
	// <importpath>.<Func>:<argIndex> or <importpath>.<Type>.<Method>:<argIndex>.
	Sinks []string `json:"sinks"`
}

// New returns the plugin for the given settings.
func New(settings any) (register.LinterPlugin, error) {
	s, err := register.DecodeSettings[Settings](settings)
	if err != nil {
		return nil, fmt.Errorf("settings: %w", err)
	}
	a, err := cardinalint.New(s.Sinks)
	if err != nil {
		return nil, fmt.Errorf("settings: %w", err)
	}
	return &plugin{analyzer: a}, nil
}

type plugin struct{ analyzer *analysis.Analyzer }

func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{p.analyzer}, nil
}

// GetLoadMode returns the types-info mode: the analyzer needs type
// information and SSA, and follows dependencies through facts.
func (p *plugin) GetLoadMode() string { return register.LoadModeTypesInfo }
