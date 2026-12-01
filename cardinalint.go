// Package cardinalint reports metric labels whose values can come from
// unbounded request data, such as the raw URL path or Host header.
package cardinalint

import (
	"strings"

	"golang.org/x/tools/go/analysis"
)

const doc = `reports metric labels whose values can come from unbounded request data

cardinalint tracks values of incoming requests that the client controls
(raw path and Host, path parameters, headers, gRPC incoming metadata,
client IP) to metric label values (Prometheus client_golang vector
methods, OTel metric attributes, and -sinks wrappers).

Test files are not read.

A finding is suppressed by "//cardinalint:ignore <reason>" on the line of
the call or the line above it. A directive without a reason does not
suppress and is reported.`

const sinksUsage = "comma-separated wrapper sinks, each " + sinksFormat +
	"; arguments from the 0-based declared parameter argIndex on (variadic included) are label values"

// Analyzer reports unbounded values reaching metric labels. Its -sinks
// flag declares wrapper sinks.
var Analyzer = newAnalyzer(new(sinkConfig))

// New returns an analyzer like Analyzer whose wrapper sinks are the given
// -sinks entries, each <importpath>.<Func>:<argIndex> or
// <importpath>.<Type>.<Method>:<argIndex>.
func New(sinks []string) (*analysis.Analyzer, error) {
	cfg := new(sinkConfig)
	if err := cfg.Set(strings.Join(sinks, ",")); err != nil {
		return nil, err
	}
	return newAnalyzer(cfg), nil
}

// newAnalyzer returns the reporting analyzer and its own engine, both
// reading sinks. Its -sinks flag sets sinks.
//
// Facts exported by the engine depend on sinks: a function that passes a
// parameter to a declared wrapper is a sink helper for its callers. They
// stay correct under caching because every driver keys them on the
// configuration: go vet hashes the tool's flags into each package's
// action ID, singlechecker and analysistest recompute facts on each run,
// and golangci-lint salts its cache with a hash of linters.settings.
func newAnalyzer(sinks *sinkConfig) *analysis.Analyzer {
	flow := newFlowAnalyzer(sinks)
	a := &analysis.Analyzer{
		Name:     "cardinalint",
		Doc:      doc,
		URL:      "https://github.com/getsadzeg/cardinalint",
		Requires: []*analysis.Analyzer{flow},
		Run: func(pass *analysis.Pass) (any, error) {
			report(pass, pass.ResultOf[flow].([]finding))
			return nil, nil
		},
	}
	a.Flags.Var(sinks, "sinks", sinksUsage)
	return a
}

// report reports the findings that no //cardinalint:ignore directive
// suppresses, and each directive that lacks a reason.
func report(pass *analysis.Pass, findings []finding) {
	ignored := ignoredLines(pass)
	for _, f := range findings {
		if inTestFile(pass.Fset, f.pos) {
			continue
		}
		p := pass.Fset.Position(f.pos)
		if ignored[fileLine{p.Filename, p.Line}] || ignored[fileLine{p.Filename, p.Line - 1}] {
			continue
		}
		pass.Report(analysis.Diagnostic{Pos: f.pos, Message: f.message})
	}
}

const ignoreDirective = "//cardinalint:ignore"

type fileLine struct {
	file string
	line int
}

// ignoredLines returns the lines that hold a //cardinalint:ignore
// directive with a reason, and reports directives without one.
func ignoredLines(pass *analysis.Pass) map[fileLine]bool {
	out := map[fileLine]bool{}
	for _, f := range pass.Files {
		if inTestFile(pass.Fset, f.FileStart) {
			continue
		}
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				reason, ok := strings.CutPrefix(c.Text, ignoreDirective)
				if !ok || reason != "" && !startsWithSpace(reason) {
					continue // not this directive (//cardinalint:ignored)
				}
				if strings.TrimSpace(reason) == "" {
					pass.Report(analysis.Diagnostic{
						Pos:     c.Pos(),
						Message: "cardinalint:ignore needs a reason: //cardinalint:ignore <why this label is bounded>",
					})
					continue
				}
				p := pass.Fset.Position(c.Pos())
				out[fileLine{p.Filename, p.Line}] = true
			}
		}
	}
	return out
}

func startsWithSpace(s string) bool { return s[0] == ' ' || s[0] == '\t' }
