package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/getsadzeg/cardinalint/corpus/internal/corpus"
)

func TestNamedExprs(t *testing.T) {
	const p = "unbounded metric label: value comes from "
	for _, tc := range []struct {
		msg  string
		want []string
	}{
		{p + "request URL path (r.URL.Path)", []string{"r.URL.Path"}},
		{p + "request Host (c.Request().Host), request URL path (c.Request().URL.Path)", []string{"c.Request().Host", "c.Request().URL.Path"}},
		{p + "request header (r.Header.Get(\"a, b) (c\")), request Host (r.Host)", []string{`r.Header.Get("a, b) (c")`, "r.Host"}},
		{p + "request header (r.Header.Get(`\"`)), request Host (r.Host)", []string{"r.Header.Get(`\"`)", "r.Host"}},
		{p + `request header (f("\")", ')')), request Host (r.Host)`, []string{`f("\")", ')')`, "r.Host"}},
		{p + "route path in the ErrorHandler (raw path for unmatched requests) (c.Route().Path)", []string{"c.Route().Path"}},
		{p + "request header (req.Header.Values(X)) via util.Get, passed to a label in metrics.Observe", []string{"req.Header.Values(X)"}},
		{p + "request header (r.Header.Get(x)) via a.F, request header (r.Header.Get(x)) via a.G", []string{"r.Header.Get(x)", "r.Header.Get(x)"}},
	} {
		got, err := namedExprs(tc.msg)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("namedExprs(%q) = %q, %v; want %q", tc.msg, got, err, tc.want)
		}
	}
	for _, msg := range []string{
		"something else",
		p,
		p + "request header",
		p + "request header (r.Host",
		p + "request Host (r.Host), and more",
	} {
		if got, err := namedExprs(msg); err == nil {
			t.Errorf("namedExprs(%q) = %q, want an error", msg, got)
		}
	}
}

func TestCheckOrigin(t *testing.T) {
	dir := t.TempDir()
	src := "package p\n\nfunc f(r req) {\n\tg(r.URL.Path,\n\t\tr.Header.Get(\"X\"))\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		o  corpus.Origin
		ok bool
	}{
		{corpus.Origin{File: "p.go", Line: 4, Expr: "r.URL.Path"}, true},
		{corpus.Origin{File: "p.go", Line: 5, Expr: `r.Header.Get("X")`}, true},
		{corpus.Origin{File: "p.go", Line: 5, Expr: "r.URL.Path"}, false},
		{corpus.Origin{File: "p.go", Line: 4, Expr: "r.Host"}, false},
		{corpus.Origin{File: "q.go", Line: 4, Expr: "r.Host"}, false},
	} {
		if err := checkOrigin(dir, tc.o); (err == nil) != tc.ok {
			t.Errorf("checkOrigin(%+v) = %v", tc.o, err)
		}
	}
}

func row(id, label, verdict string, inScope bool, exprs ...string) corpus.Row {
	r := corpus.Row{ID: id, Label: label, Verdict: verdict, InScope: inScope}
	for _, e := range exprs {
		r.Origins = append(r.Origins, corpus.Origin{File: "p.go", Line: 1, Expr: e})
	}
	return r
}

// score scores one call at p.go:10 (with further calls at match) whose
// labels are rows. Each warning is a line and the expressions it names.
func score(t *testing.T, rows []corpus.Row, match []int, warnings map[int][]string) *setScore {
	t.Helper()
	e := &corpus.Expected{Repo: "r", File: "p.go", Line: 10, Verdict: "bounded", Rows: rows}
	rank := []string{"bounded", "unclear", "unbounded"}
	for _, r := range rows {
		if slices.Index(rank, r.Verdict) > slices.Index(rank, e.Verdict) {
			e.Verdict = r.Verdict
		}
		e.InScope = e.InScope || r.InScope
	}
	spans := []span{{file: "p.go", start: 10, end: 10}}
	for _, l := range match {
		e.Match = append(e.Match, corpus.Location{File: "p.go", Line: l})
		spans = append(spans, span{file: "p.go", start: l, end: l})
	}
	res := &repoResult{ID: "r", Repo: "r", Set: corpus.SetStudy, Status: "ok",
		expected: []*corpus.Expected{e}, spans: map[*corpus.Expected][]span{e: spans}}
	for line, exprs := range warnings {
		var items []string
		for _, x := range exprs {
			items = append(items, "request data ("+x+")")
		}
		d, err := newDiag("p.go", line, 1, "unbounded metric label: value comes from "+strings.Join(items, ", "), "p")
		if err != nil {
			t.Fatal(err)
		}
		res.diags = append(res.diags, d)
	}
	return buildScorecard([]*repoResult{res}, nil, false).set(corpus.SetStudy)
}

func caught(sc *setScore) (ids []string) {
	for _, f := range sc.Findings {
		if f.Caught {
			ids = append(ids, f.Rows...)
		}
	}
	return ids
}

var hostAndURL = []corpus.Row{
	row("S1", "method", "bounded", false, "r.Method"),
	row("S2", "host", "unbounded", true, "r.Host"),
	row("S3", "url", "unbounded", true, "r.URL.Path"),
}

// A warning that names one value does not catch the other label.
func TestEachLabelOnItsOwn(t *testing.T) {
	for _, tc := range []struct {
		named, caught []string
	}{
		{[]string{"r.Host", "r.URL.Path"}, []string{"S2", "S3"}},
		{[]string{"r.Host"}, []string{"S2"}},
		{[]string{"r.URL.Path"}, []string{"S3"}},
	} {
		sc := score(t, hostAndURL, nil, map[int][]string{10: tc.named})
		if got := caught(sc); !slices.Equal(got, tc.caught) {
			t.Errorf("named %q: caught %q, want %q", tc.named, got, tc.caught)
		}
		if s := sc.Summary; s.FalseAlarms != 0 || s.WrongValues != 0 || s.Missed != 2-len(tc.caught) {
			t.Errorf("named %q: summary %+v", tc.named, s)
		}
	}
}

// A warning on a line with an unbounded label is still a false alarm when
// it names the value of a safe label.
func TestSafeLabelValue(t *testing.T) {
	sc := score(t, hostAndURL, nil, map[int][]string{10: {"r.Method", "r.Host", "r.URL.Path"}})
	if s := sc.Summary; s.Caught != 2 || s.FalseAlarms != 1 {
		t.Fatalf("summary = %+v", s)
	}
	if f := sc.FalseAlarms[0]; !slices.Equal(f.Values, []string{"r.Method"}) || !slices.Equal(f.Labels, []string{"method"}) {
		t.Errorf("false alarm = %+v", f)
	}
	// The warning misses both dangerous labels and names the safe one.
	sc = score(t, hostAndURL, nil, map[int][]string{10: {"r.Method"}})
	if s := sc.Summary; s.Caught != 0 || s.Missed != 2 || s.FalseAlarms != 1 {
		t.Errorf("summary = %+v", s)
	}
}

// A value that a dangerous and a safe label share is not a false alarm, and
// the row says it can't be told apart.
func TestSharedValue(t *testing.T) {
	rows := []corpus.Row{
		row("S1", "server.port", "bounded", false, "r.Host"),
		row("S2", "server.address", "unbounded", true, "r.Host"),
		row("S3", "http.route", "unbounded", true, "r.URL.Path"),
	}
	sc := score(t, rows, nil, map[int][]string{10: {"r.Host", "r.URL.Path"}})
	if s := sc.Summary; s.Caught != 2 || s.FalseAlarms != 0 {
		t.Errorf("summary = %+v", s)
	}
	if got := sc.Findings[0].SharedWith; !slices.Equal(got, []string{"server.port"}) {
		t.Errorf("S2 shared with %q", got)
	}
	if got := sc.Findings[1].SharedWith; got != nil {
		t.Errorf("S3 shared with %q", got)
	}
}

// A value no label of the call holds is wrong, unless a label of unknown
// origin may hold it.
func TestUnexplainedValue(t *testing.T) {
	warn := map[int][]string{10: {"r.Host", "r.URL.Path", "r.Referer()"}}
	sc := score(t, hostAndURL, nil, warn)
	if s := sc.Summary; s.Caught != 2 || s.WrongValues != 1 || s.FalseAlarms != 0 {
		t.Fatalf("summary = %+v", s)
	}
	if f := sc.WrongValues[0]; !slices.Equal(f.Values, []string{"r.Referer()"}) {
		t.Errorf("wrong value = %+v", f)
	}
	unknown := corpus.Row{ID: "S4", Label: "<custom>", Origin: "unknown", Verdict: "unclear"}
	sc = score(t, append(slices.Clone(hostAndURL), unknown), nil, warn)
	if s := sc.Summary; s.Caught != 2 || s.WrongValues != 0 || s.UnclearFlags != 1 {
		t.Errorf("with an unknown label: summary = %+v", s)
	}
}

// A label with several origins is caught when all of them are named.
func TestSeveralOrigins(t *testing.T) {
	rows := []corpus.Row{row("S1", "client", "unbounded", true, "r.RemoteAddr", `r.Header.Get("X-Real-IP")`)}
	sc := score(t, rows, nil, map[int][]string{10: {"r.RemoteAddr"}})
	if s := sc.Summary; s.Caught != 0 || s.Missed != 1 || s.WrongValues != 0 {
		t.Errorf("one named: summary = %+v", s)
	}
	sc = score(t, rows, nil, map[int][]string{10: {"r.RemoteAddr", `r.Header.Get("X-Real-IP")`}})
	if s := sc.Summary; s.Caught != 1 {
		t.Errorf("both named: summary = %+v", s)
	}
}

// Unclear labels are judged on their own too.
func TestUnclearLabel(t *testing.T) {
	rows := []corpus.Row{
		row("S1", "user", "bounded", false, `r.Header.Get("U")`),
		row("S2", "repo", "unclear", true, "r.URL.Path"),
	}
	sc := score(t, rows, nil, map[int][]string{10: {"r.URL.Path"}})
	if s := sc.Summary; s.UnclearFlags != 1 || s.FalseAlarms != 0 || !sc.OtherInScope[0].Caught {
		t.Errorf("repo named: summary = %+v", s)
	}
	sc = score(t, rows, nil, map[int][]string{10: {`r.Header.Get("U")`}})
	if s := sc.Summary; s.UnclearFlags != 0 || s.FalseAlarms != 1 || sc.OtherInScope[0].Caught {
		t.Errorf("user named: summary = %+v", s)
	}
}

// A row that can't be scored is neither caught nor missed.
func TestUnscoredRow(t *testing.T) {
	r := row("S1", "http.route", "unbounded", true)
	r.Unscored = "the call does not record this label"
	rows := []corpus.Row{r, row("S2", "server.address", "unbounded", true, "r.Host")}
	sc := score(t, rows, nil, map[int][]string{10: {"r.Host", "r.URL.Path"}})
	if s := sc.Summary; s.Caught != 1 || s.Missed != 0 || s.Unscored != 1 || s.WrongValues != 1 {
		t.Errorf("summary = %+v", s)
	}
}

// With further calls, the row lists those that named its value.
func TestNamedAtCalls(t *testing.T) {
	rows := []corpus.Row{row("S1", "host", "unbounded", true, "r.Host"), row("S2", "url", "unbounded", true, "r.URL.Path")}
	sc := score(t, rows, []int{20, 30}, map[int][]string{20: {"r.Host"}, 30: {"r.Host", "r.URL.Path"}})
	if s := sc.Summary; s.Caught != 2 {
		t.Fatalf("summary = %+v", s)
	}
	for i, want := range []int{2, 1} {
		if got := sc.Findings[i]; len(got.NamedAt) != want || got.Calls != 2 {
			t.Errorf("%s: named at %q of %d calls", got.Label, got.NamedAt, got.Calls)
		}
	}
}

// A call without recorded origins is judged as a whole.
func TestWholeCall(t *testing.T) {
	for _, tc := range []struct {
		verdict string
		count   func(s summary) int
	}{
		{"bounded", func(s summary) int { return s.FalseAlarms }},
		{"unclear", func(s summary) int { return s.UnclearFlags }},
		{"unbounded", func(s summary) int { return s.OutOfScopeFlags }},
	} {
		sc := score(t, []corpus.Row{row("S1", "a", tc.verdict, false)}, nil, map[int][]string{10: {"r.Host"}})
		if tc.count(sc.Summary) != 1 || sc.Summary.WrongValues != 0 {
			t.Errorf("%s: summary = %+v", tc.verdict, sc.Summary)
		}
	}
}
