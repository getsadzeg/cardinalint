package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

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
		Rows: []corpus.Row{row("S1", "url", "unbounded", true, "a")}}
	bnd := &corpus.Expected{Repo: "r", File: "p.go", Line: 8, Verdict: "bounded",
		Rows: []corpus.Row{{ID: "S2", Label: "code", Verdict: "bounded"}}}
	res := &repoResult{ID: "r", Repo: "r", Set: corpus.SetStudy, Status: "ok",
		expected: []*corpus.Expected{unb, bnd},
		spans: map[*corpus.Expected][]span{
			unb: {{file: "p.go", start: 4, end: 7}},
			bnd: {{file: "p.go", start: 8, end: 8}},
		},
		diags: []diag{
			{File: "p.go", Line: 6, Message: "unbounded", exprs: []string{"a"}},
			{File: "p.go", Line: 8, Message: "oops"},
			{File: "p.go", Line: 2, Message: "elsewhere"},
		},
	}
	held := &repoResult{ID: "h", Repo: "h", Set: corpus.SetHeldout, Status: "ok",
		expected: []*corpus.Expected{{Repo: "h", File: "p.go", Line: 4, Verdict: "unbounded", InScope: true,
			Rows: []corpus.Row{row("H1", "host", "unbounded", true, "a")}}},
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

func TestSplitJSON(t *testing.T) {
	const msg = "unbounded metric label: value comes from request URL path (r.URL.Path)"
	out := "# p\n{\n\t\"p [p.test]\": {\n\t\t\"cardinalint\": [{\"posn\": \"/r/a.go:3:4\", \"message\": \"" + msg + "\"}]\n\t}\n}\n# q\n{}\ngo: downloading x v1\ngo: found x in x v1\nq.go:1:2: undefined: x\n"
	trees, rest := splitJSON(out)
	if len(trees) != 1 || len(rest) != 1 || rest[0] != "q.go:1:2: undefined: x" {
		t.Fatalf("%q %q", trees, rest)
	}
	ds, errs, err := parseTree(trees[0], "/r")
	if err != nil || len(errs) != 0 || len(ds) != 1 || !ds[0].same(diag{File: "a.go", Line: 3, Col: 4, Message: msg}) || ds[0].Package != "p" {
		t.Fatalf("%+v %q %v", ds, errs, err)
	}
	if _, rest := splitJSON("{\n\t\"p\": {"); len(rest) != 1 {
		t.Fatalf("truncated: %q", rest)
	}
}

// A child that inherits the lock file holds the lock after the scorer is gone.
func TestLockOutlivesScorer(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", "")
	f, err := lock()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "30")
	cmd.ExtraFiles = []*os.File{f}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	got := make(chan error)
	go func() {
		f, err := lock()
		if err == nil {
			f.Close()
		}
		got <- err
		close(got)
	}()
	select {
	case err := <-got:
		t.Errorf("got the lock while the child runs (%v)", err)
	case <-time.After(300 * time.Millisecond):
	}
	cmd.Process.Kill()
	cmd.Wait()
	if err := <-got; err != nil {
		t.Error(err)
	}
}
