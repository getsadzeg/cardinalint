// How a warning is judged: a row is caught when a warning at its call names
// every expression the label's value is read from. The expressions are in
// corpus/origins.json and corpus/origins_heldout.json, by row id, written by
// hand from the labels and the pinned source, never from the analyzer's
// output; corpus/expected merges them into the expected files. The labelled
// CSVs stay as they were.
//
// What this can't tell: expressions are compared as text, so a label read
// from the same expression in several places counts when one of the reads is
// named; labels that hold the same value are not told apart (SharedWith); and
// when labels share a slice or map, swapped labels go unnoticed. A row with
// several calls (gf's, through -sinks) counts when one of them names its
// value (NamedAt).

package main

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"github.com/getsadzeg/cardinalint/corpus/internal/corpus"
)

const (
	warningPrefix   = "unbounded metric label: value comes from "
	helperSuffix    = ", passed to a label in "
	directivePrefix = "cardinalint:ignore "
)

// namedExprs returns the source expressions a warning names. Its values are
// separated by commas, each "description (expression)[ via function]".
func namedExprs(msg string) ([]string, error) {
	if strings.HasPrefix(msg, directivePrefix) {
		return nil, nil // not a warning about a label
	}
	rest, ok := strings.CutPrefix(msg, warningPrefix)
	if !ok {
		return nil, fmt.Errorf("not a warning this scorer can read: %q", msg)
	}
	var exprs []string
	for rest != "" {
		expr, tail, ok := cutValue(rest)
		if !ok {
			return nil, fmt.Errorf("no expression in %q: %q", rest, msg)
		}
		exprs = append(exprs, expr)
		if strings.HasPrefix(tail, helperSuffix) {
			break
		}
		rest, ok = strings.CutPrefix(tail, ", ")
		if tail != "" && (!ok || rest == "") {
			return nil, fmt.Errorf("unexpected %q: %q", tail, msg)
		}
	}
	if len(exprs) == 0 {
		return nil, fmt.Errorf("no value named: %q", msg)
	}
	return exprs, nil
}

// cutValue returns the expression of the first value of s, its last group
// of parentheses, and what follows the value.
func cutValue(s string) (expr, tail string, ok bool) {
	for i := 0; i < len(s); {
		switch {
		case s[i] == '(':
			end := closingParen(s, i)
			if end < 0 {
				return "", "", false
			}
			expr, ok = s[i+1:end], true
			i = end + 1
		case ok && strings.HasPrefix(s[i:], " via "):
			i += len(" via ")
			for i < len(s) && s[i] != ',' && s[i] != ' ' {
				i++
			}
			return expr, s[i:], true
		case s[i] == ',' || ok && !strings.HasPrefix(s[i:], " ("):
			return expr, s[i:], ok
		default:
			i++
		}
	}
	return expr, "", ok
}

// closingParen returns the index of the parenthesis closing the one at
// s[open], skipping Go literals, or -1.
func closingParen(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch c := s[i]; c {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i
			}
		case '"', '\'', '`':
			for i++; i < len(s) && s[i] != c; i++ {
				if s[i] == '\\' && c != '`' {
					i++
				}
			}
		}
	}
	return -1
}

// checkOrigin reports an error unless the origin's expression starts or ends
// on its line of the pinned source.
func checkOrigin(repoDir string, o corpus.Origin) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(repoDir, o.File), nil, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && types.ExprString(e) == o.Expr {
			found = found || fset.Position(e.Pos()).Line == o.Line || fset.Position(e.End()).Line == o.Line
		}
		return !found
	})
	if !found {
		return fmt.Errorf("origin %s:%d: no expression %s on this line", o.File, o.Line, o.Expr)
	}
	return nil
}

// meaning is what naming a value at a call says about the analyzer.
type meaning int

const (
	meansCaught     meaning = iota // an in-scope unbounded label holds it
	meansOutOfScope                // only out-of-scope unbounded labels hold it
	meansUnclear                   // only unclear labels hold it, or may hold it
	meansFalseAlarm                // only bounded labels hold it
	meansWrong                     // no label of the call holds it
)

// meaningOf returns what naming expr means at a call whose labels are rows,
// and the labels that hold the value.
func meaningOf(expr string, rows []corpus.Row) (meaning, []string) {
	best := meansWrong
	var labels []string
	for _, r := range rows {
		if !holds(r, expr) {
			continue
		}
		labels = append(labels, r.Label)
		best = min(best, rowMeaning(r))
	}
	if best == meansWrong {
		for _, r := range rows {
			if r.Origin == "unknown" && len(r.Origins) == 0 {
				labels = append(labels, r.Label)
				best = meansUnclear
			}
		}
	}
	return best, labels
}

func rowMeaning(r corpus.Row) meaning {
	switch {
	case r.Verdict == "bounded":
		return meansFalseAlarm
	case r.Verdict == "unclear":
		return meansUnclear
	case r.InScope:
		return meansCaught
	}
	return meansOutOfScope
}

func holds(r corpus.Row, expr string) bool {
	return slices.ContainsFunc(r.Origins, func(o corpus.Origin) bool { return o.Expr == expr })
}

// namesAll reports whether the diagnostic names every origin of row r.
func namesAll(d diag, r corpus.Row) bool {
	for _, o := range r.Origins {
		if !slices.Contains(d.exprs, o.Expr) {
			return false
		}
	}
	return len(r.Origins) > 0
}

// sharedWith returns the labels of the call other than r that hold one of
// r's values.
func sharedWith(r corpus.Row, rows []corpus.Row) []string {
	var out []string
	for _, other := range rows {
		if other.ID != r.ID && slices.ContainsFunc(r.Origins, func(o corpus.Origin) bool { return holds(other, o.Expr) }) {
			out = append(out, other.Label)
		}
	}
	return out
}

// judge records what a diagnostic at the matched sinks means: per value when
// the sinks' rows have origins, for the call as a whole otherwise.
func (sc *setScore) judge(fl flagged, d diag, matched []*corpus.Expected) {
	var rows []corpus.Row
	for _, e := range matched {
		rows = append(rows, e.Rows...)
	}
	best := matched[0]
	fl.Sink = fmt.Sprintf("%s:%d", best.File, best.Line)
	if !slices.ContainsFunc(rows, func(r corpus.Row) bool { return len(r.Origins) > 0 }) {
		m := meansFalseAlarm
		for _, r := range rows {
			m = min(m, rowMeaning(r))
		}
		for _, r := range rows {
			if rowMeaning(r) == m {
				fl.Labels = append(fl.Labels, r.Label)
			}
		}
		sc.add(m, fl)
		return
	}
	byMeaning := map[meaning]*flagged{}
	for _, expr := range d.exprs {
		m, labels := meaningOf(expr, rows)
		if byMeaning[m] == nil {
			c := fl
			byMeaning[m] = &c
		}
		f := byMeaning[m]
		f.Values = append(f.Values, expr)
		for _, l := range labels {
			if !slices.Contains(f.Labels, l) {
				f.Labels = append(f.Labels, l)
			}
		}
	}
	for m, f := range byMeaning {
		sc.add(m, *f)
	}
}

func (sc *setScore) add(m meaning, fl flagged) {
	switch m {
	case meansOutOfScope:
		sc.OutOfScopeFlags = append(sc.OutOfScopeFlags, fl)
	case meansUnclear:
		sc.UnclearFlags = append(sc.UnclearFlags, fl)
	case meansFalseAlarm:
		sc.FalseAlarms = append(sc.FalseAlarms, fl)
	case meansWrong:
		sc.WrongValues = append(sc.WrongValues, fl)
	}
}

func compareFlagged(a, b flagged) int {
	return cmp.Or(cmp.Compare(a.Repo, b.Repo), cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
}
