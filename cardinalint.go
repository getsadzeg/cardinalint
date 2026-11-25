// Package cardinalint reports metric labels whose values can come from
// unbounded request data, such as the raw URL path or Host header.
package cardinalint

import (
	"golang.org/x/tools/go/analysis"
)

// Analyzer reports unbounded values reaching metric labels.
var Analyzer = &analysis.Analyzer{
	Name:     "cardinalint",
	Doc:      "reports metric labels whose values can come from unbounded request data",
	Requires: []*analysis.Analyzer{flowAnalyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range pass.ResultOf[flowAnalyzer].([]finding) {
		pass.Report(analysis.Diagnostic{Pos: f.pos, Message: f.message})
	}
	return nil, nil
}
