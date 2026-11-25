package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/getsadzeg/cardinalint/corpus/internal/corpus"
)

func TestSplitPosn(t *testing.T) {
	f, l, c := splitPosn("/a/b:c/x.go:12:3")
	if f != "/a/b:c/x.go" || l != 12 || c != 3 {
		t.Fatalf("got %q %d %d", f, l, c)
	}
}

func TestSinkSpanAndMatching(t *testing.T) {
	dir := t.TempDir()
	src := `package p

func f(v vec, a, b string) {
	v.WithLabelValues(
		a,
		b,
	).Inc()
	v.WithLabelValues(a).Inc()
}
`
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := sinkSpan(dir, corpus.Location{File: "p.go", Line: 4})
	if err != nil || s.start != 4 || s.end != 7 {
		t.Fatalf("span = %+v, %v", s, err)
	}
	if _, err := sinkSpan(dir, corpus.Location{File: "p.go", Line: 5}); err == nil {
		t.Fatal("want error for a line where no call starts")
	}

	unb := &corpus.Expected{Repo: "r", File: "p.go", Line: 4, Verdict: "unbounded", InScope: true,
		Rows: []corpus.Row{{ID: "S1", Label: "url", Verdict: "unbounded", InScope: true}}}
	bnd := &corpus.Expected{Repo: "r", File: "p.go", Line: 8, Verdict: "bounded",
		Rows: []corpus.Row{{ID: "S2", Label: "code", Verdict: "bounded"}}}
	res := &repoResult{ID: "r", Repo: "r", Set: corpus.SetStudy, Status: "ok",
		expected: []*corpus.Expected{unb, bnd},
		spans: map[*corpus.Expected][]span{
			unb: {{file: "p.go", start: 4, end: 7}},
			bnd: {{file: "p.go", start: 8, end: 8}},
		},
		diags: []diag{
			{File: "p.go", Line: 6, Message: "unbounded"},
			{File: "p.go", Line: 8, Message: "oops"},
			{File: "p.go", Line: 2, Message: "elsewhere"},
		},
	}
	held := &repoResult{ID: "h", Repo: "h", Set: corpus.SetHeldout, Status: "ok",
		expected: []*corpus.Expected{{Repo: "h", File: "p.go", Line: 4, Verdict: "unbounded", InScope: true,
			Rows: []corpus.Row{{ID: "H1", Label: "host", Verdict: "unbounded", InScope: true}}}},
	}
	held.spans = map[*corpus.Expected][]span{held.expected[0]: {{file: "p.go", start: 4, end: 7}}}
	sc := buildScorecard([]*repoResult{res, held}, nil, false)
	study, heldout := sc.set(corpus.SetStudy), sc.set(corpus.SetHeldout)
	if study == nil || heldout == nil {
		t.Fatalf("sets = %+v", sc.Sets)
	}
	if s := study.Summary; s.Caught != 1 || s.Missed != 0 || s.FalseAlarms != 1 || s.UnlabeledFlags != 1 || s.Repos != 1 {
		t.Fatalf("study summary = %+v", s)
	}
	if s := heldout.Summary; s.Caught != 0 || s.Missed != 1 || s.FalseAlarms != 0 || s.Repos != 1 {
		t.Fatalf("held-out summary = %+v", s)
	}
}
