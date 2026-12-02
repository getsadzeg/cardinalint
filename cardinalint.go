// Package cardinalint reports metric labels whose values can come from
// unbounded request data, such as the raw URL path or Host header.
package cardinalint

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const doc = `reports metric labels whose values can come from unbounded request data

cardinalint tracks values of incoming requests that the client controls
(raw path and Host, path parameters, headers, gRPC incoming metadata,
client IP) to metric label values (Prometheus client_golang vector
methods, OTel metric attributes, and -sinks wrappers).

Test files are not analyzed.

A "//cardinalint:ignore <reason>" comment suppresses the findings in one
statement or declaration: the one it is in or trails, or else, on a line of
its own, the one that starts right below it. Bodies (of if, for, switch
and functions, also function literals) and the members of a grouped
declaration need their own comments, unless they lie wholly on the line of
the directive or on the first line of what it covers. A directive without a reason does not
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
			res := pass.ResultOf[flow].(*flowResult)
			report(pass, append(res.findings, sinkProblems(pass, res.pkg, sinks)...))
			return nil, nil
		},
	}
	a.Flags.Var(sinks, "sinks", sinksUsage)
	return a
}

// report reports the findings that no //cardinalint:ignore directive
// suppresses, and each directive that lacks a reason.
func report(pass *analysis.Pass, findings []finding) {
	stmts, ignored := ignoredStmts(pass)
	reported := map[string]bool{}
	for _, f := range findings {
		if ignored[stmts.at(f.pos).stmt] || f.once && reported[f.message] {
			continue
		}
		reported[f.message] = true
		pass.Report(analysis.Diagnostic{Pos: f.pos, Message: f.message})
	}
}

const ignoreDirective = "//cardinalint:ignore"

// ignoredStmts returns the statements that //cardinalint:ignore directives
// with a reason cover, with the regions of their files, and reports
// directives without one.
func ignoredStmts(pass *analysis.Pass) (regions, map[ast.Node]bool) {
	var all regions
	ignored := map[ast.Node]bool{}
	for _, f := range productionFiles(pass) {
		var rs regions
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
				if rs == nil {
					rs = fileRegions(f)
				}
				if stmt := rs.covered(pass.Fset, cg, c); stmt != nil {
					ignored[stmt] = true
					rs.oneLine(pass.Fset, stmt, c, ignored)
				}
			}
		}
		all = append(all, rs...)
	}
	return all, ignored
}

func startsWithSpace(s string) bool { return s[0] == ' ' || s[0] == '\t' }

// A region is the extent [from, to) of a statement or declaration, or of
// the inside of a block, between the statements it holds (stmt is nil).
type region struct {
	from, to token.Pos
	stmt     ast.Node
}

func (r region) holds(pos token.Pos) bool { return r.from <= pos && pos < r.to }

// regions are in an order where inner regions follow the outer ones.
type regions []region

// fileRegions returns the regions of f. A clause of a switch or select is a
// statement up to its colon; what follows are statements of the switch.
func fileRegions(f *ast.File) regions {
	rs := regions{{f.Name.End(), f.FileEnd, nil}}
	stmt := func(n ast.Node) { rs = append(rs, region{n.Pos(), n.End(), n}) }
	stmts := func(list []ast.Stmt) {
		for _, s := range list {
			switch s := s.(type) {
			case *ast.CaseClause:
				rs = append(rs, region{s.Pos(), s.Colon + 1, s})
			case *ast.CommClause:
				rs = append(rs, region{s.Pos(), s.Colon + 1, s})
			default:
				stmt(s)
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.File:
			for _, d := range n.Decls {
				stmt(d)
			}
		case *ast.GenDecl:
			if n.Lparen.IsValid() {
				rs = append(rs, region{n.Lparen + 1, n.Rparen, nil})
				for _, s := range n.Specs {
					stmt(s)
				}
			}
		case *ast.BlockStmt:
			rs = append(rs, region{n.Lbrace + 1, n.Rbrace, nil})
			stmts(n.List)
		case *ast.CaseClause:
			stmts(n.Body)
		case *ast.CommClause:
			stmts(n.Body)
		case *ast.IfStmt:
			if elseIf, ok := n.Else.(*ast.IfStmt); ok {
				stmt(elseIf)
			}
		}
		return true
	})
	return rs
}

// at returns the innermost region that holds pos.
func (rs regions) at(pos token.Pos) region {
	var in region
	for _, r := range rs {
		if r.holds(pos) {
			in = r
		}
	}
	return in
}

// oneLine adds to ignored the statements in stmt that lie wholly on the
// line of the directive c or on the first line of stmt, such as those of
// a one-line function literal, which can hold no comment of their own.
func (rs regions) oneLine(fset *token.FileSet, stmt ast.Node, c *ast.Comment, ignored map[ast.Node]bool) {
	line := func(pos token.Pos) int { return fset.PositionFor(pos, false).Line }
	for _, r := range rs {
		if r.stmt == nil || r.from < stmt.Pos() || r.to > stmt.End() {
			continue
		}
		if l := line(r.from); l == line(r.to-1) && (l == line(c.Pos()) || l == line(stmt.Pos())) {
			ignored[r.stmt] = true
		}
	}
}

// covered returns the statement that the directive c in cg covers, or nil.
func (rs regions) covered(fset *token.FileSet, cg *ast.CommentGroup, c *ast.Comment) ast.Node {
	in := rs.at(c.Pos())
	if in.stmt != nil || in.to == token.NoPos {
		return in.stmt
	}
	// The comment is between statements: find the end of the code in front
	// of it and the statement after it.
	before := in.from - 1 // such as an opening brace
	var next region
	for _, r := range rs {
		if r.stmt == nil || !in.holds(r.from) {
			continue
		}
		if r.to <= c.Pos() {
			before = max(before, r.to-1)
		} else if r.from > c.Pos() && (next.stmt == nil || r.from < next.from) {
			next = r
		}
	}
	line := func(pos token.Pos) int { return fset.PositionFor(pos, false).Line }
	switch {
	case line(before) == line(c.Pos()):
		return rs.at(before).stmt
	case next.stmt != nil && line(next.from) <= line(cg.End())+1:
		return next.stmt
	}
	return nil
}
