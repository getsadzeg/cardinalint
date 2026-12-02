package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

func TestRelPaths(t *testing.T) {
	modCache = "/home/u/go/pkg/mod"
	defer func() { modCache = "" }()
	got := relPaths("/r/a/b.go:3:4: undefined: x (build constraints exclude all Go files in /home/u/go/pkg/mod/example.com/y@v1.0.0)", "/r")
	want := "a/b.go:3:4: undefined: x (build constraints exclude all Go files in $GOMODCACHE/example.com/y@v1.0.0)"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

// The tools go vet starts inherit the lock, so it outlives the scorer.
func TestLockOutlivesScorer(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", "")
	dir := t.TempDir()
	pid := filepath.Join(dir, "pid")
	// A go command whose tool keeps running after it exits.
	fake := "#!/bin/sh\nsleep 30 >/dev/null 2>&1 &\necho $! >" + pid + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	var err error
	if lockFile, err = lock(); err != nil {
		t.Fatal(err)
	}
	vet(&moduleRun{}, &binary{goBin: dir}, dir, os.Environ(), nil)
	lockFile.Close()
	b, err := os.ReadFile(pid)
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	tool, err := os.FindProcess(n)
	if err != nil {
		t.Fatal(err)
	}
	defer tool.Kill()
	got := make(chan error, 1)
	go func() {
		f, err := lock()
		if err == nil {
			f.Close()
		}
		got <- err
	}()
	select {
	case err := <-got:
		t.Fatalf("got the lock while the tool runs (%v)", err)
	case <-time.After(300 * time.Millisecond):
	}
	tool.Kill()
	select {
	case err := <-got:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(10 * time.Second):
		t.Error("no lock after the tool was killed")
	}
}
