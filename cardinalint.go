// Package cardinalint reports metric labels whose values can come from
// unbounded request data, such as the raw URL path or Host header.
package cardinalint

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
)

// Analyzer reports unbounded values reaching metric labels.
var Analyzer = &analysis.Analyzer{
	Name:     "cardinalint",
	Doc:      "reports metric labels whose values can come from unbounded request data",
	Requires: []*analysis.Analyzer{buildssa.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	return nil, nil
}
