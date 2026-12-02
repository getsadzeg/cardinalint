package cardinalint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
)

func TestParseSinks(t *testing.T) {
	for _, tc := range []struct {
		in    string
		rules []string // member:from
		err   string
	}{
		{in: "wrappers.emit:1", rules: []string{"wrappers.emit:1"}},
		{in: "wrappers.recorder.Observe:1", rules: []string{"wrappers.recorder.Observe:1", "wrappers.recorder.Observe:2"}},
		{in: " gofr.dev/pkg/gofr/container.Metrics.RecordHistogram:3 ,\n", rules: []string{
			"gofr.dev/pkg/gofr/container.Metrics.RecordHistogram:3",
			"gofr.dev/pkg/gofr/container.Metrics.RecordHistogram:4",
		}},
		{in: "gopkg.in/yaml.v3.Marshal:0", rules: []string{"gopkg.in/yaml.v3.Marshal:0", "gopkg.in/yaml.v3.Marshal:1"}},
		{in: "example.com/m.F:0", rules: []string{"example.com/m.F:0"}},
		{in: "", rules: nil},
		{in: "wrappers.emit", err: "missing :<argIndex>"},
		{in: "wrappers.emit:-1", err: "not a non-negative integer"},
		{in: "wrappers.emit:x", err: "not a non-negative integer"},
		{in: "emit:1", err: "not a qualified function or method name"},
		{in: "example.com/m:1", err: "not a qualified function or method name"},
		{in: "example.com/m.(*T).M:1", err: "not a qualified function or method name"},
		{in: "wrappers.emit:1,wrappers.emit:2", err: "already declared"},
		{in: "wrappers.emit:1\nwrappers.record:0", rules: []string{"wrappers.emit:1", "wrappers.record:0"}},
		{in: "wrappers.emit:+1", err: "not a non-negative integer"},
		{in: "wrappers.9emit:1", err: "not a qualified function or method name"},
		{in: ".emit:1", err: "not a qualified function or method name"},
		{in: "example.com/.emit:1", err: "not a qualified function or method name"},
	} {
		entries, err := parseSinks(tc.in)
		if tc.err != "" {
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Errorf("parseSinks(%q) error = %v, want %q", tc.in, err, tc.err)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseSinks(%q): %v", tc.in, err)
			continue
		}
		var got []string
		for _, e := range entries {
			for _, r := range e.rules() {
				got = append(got, r.m.String()+":"+itoa(r.from))
			}
		}
		if strings.Join(got, " ") != strings.Join(tc.rules, " ") {
			t.Errorf("parseSinks(%q) rules = %v, want %v", tc.in, got, tc.rules)
		}
	}
}

func TestSetReplaces(t *testing.T) {
	var c sinkConfig
	for _, text := range []string{"a.F:1", "b.G:0"} {
		if err := c.Set(text); err != nil {
			t.Fatal(err)
		}
	}
	if len(c.entries) != 1 || c.entries[0].name != "b.G" || c.String() != "b.G:0" {
		t.Errorf("entries = %v, text = %q", c.entries, c.String())
	}
	if err := c.Set("bad"); err == nil || c.String() != "b.G:0" {
		t.Errorf("after a bad value: err = %v, text = %q", err, c.String())
	}
}

func itoa(i int) string { return string(rune('0' + i)) }

func TestSinksSeveralArguments(t *testing.T) {
	dir, cleanup, err := analysistest.WriteFiles(map[string]string{
		"several/several.go": `package several

import "net/http"

func emit(name, method, path string) {}

func handler(w http.ResponseWriter, r *http.Request) {
	emit("n", r.Method, r.URL.Path) // want "value comes from request URL path \\(r\\.URL\\.Path\\)$"
	emit("n", r.Host, r.URL.Path) // want "value comes from request Host \\(r\\.Host\\), request URL path \\(r\\.URL\\.Path\\)$"
	emit(r.Host, r.Method, r.Pattern)
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	a, err := New([]string{"several.emit:1"})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, a, "several")
}

// An entry may name a method through a type that embeds the interface
// declaring it (gf's gmetric.Counter embeds CounterPerformer). A function
// of another package that passes a parameter to it is a sink helper.
func TestSinksEmbedded(t *testing.T) {
	dir, cleanup, err := analysistest.WriteFiles(map[string]string{
		"example.com/gmetric/gmetric.go": `package gmetric

import "context"

type CounterPerformer interface {
	Inc(ctx context.Context, labels ...string)
}

type Counter interface {
	CounterPerformer
	Info() string
}
`,
		"example.com/helper/helper.go": `package helper

import (
	"context"

	"example.com/gmetric"
)

func Observe(c gmetric.Counter, path string) { c.Inc(context.Background(), path) }
`,
		"embedded/embedded.go": `package embedded

import (
	"net/http"

	"example.com/gmetric"
	"example.com/helper"
)

type counters struct{ gmetric.Counter }

func handler(c gmetric.Counter, cs counters) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c.Inc(r.Context(), r.Host) // want "value comes from request Host \\(r\\.Host\\)$"
		cs.Inc(r.Context(), r.Host) // want "value comes from request Host \\(r\\.Host\\)$"
		c.Inc(r.Context(), r.Method)
		helper.Observe(c, r.URL.Path) // want "value comes from request URL path \\(r\\.URL\\.Path\\), passed to a label in helper\\.Observe$"
	}
}
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	for _, sinks := range []string{"example.com/gmetric.CounterPerformer.Inc:1", "example.com/gmetric.Counter.Inc:1"} {
		t.Run(sinks, func(t *testing.T) {
			a, err := New([]string{sinks})
			if err != nil {
				t.Fatal(err)
			}
			analysistest.Run(t, dir, a, "embedded")
		})
	}
}

// Packages for TestSinkErrors: api holds the sinks, user imports it, far
// imports only user.
var sinkErrorFiles = map[string]string{
	"base/base.go": `package base

type Base struct{}

func (*Base) Promoted(name string, labels ...string) {}

type Performer interface{ Perform(label string) }
`,
	"api/api.go": `package api

import (
	"base"
	. "base"
)

var _ Performer

func Map[Param any](p Param) {}

func F(a, b string)                    {}
func Variadic(a string, l ...string)   {}
func Generic[T any](a T)               {}
func None()                            {}
func unexported(a string)              {}

var Var = func(a string) {}

type T struct {
	*base.Base
	Field func(a string)
}

func (*T) Method(a, b string) {}
func (T) Value(a string)      {}
func (T) hidden(a string)     {}

type G[K comparable, V any] struct{}

func (*G[K, V]) Method(k K, v V) {}

type I interface {
	base.Performer
	Method(a string)
}

type lower interface{ Method(a string) }

type (
	Alias   = T
	Foreign = base.Base
	Pointer = *T
	Generic2 = G[string, int]
	Defined lower
)

func local0() {
	type Local struct{}
	_ = Local{}
}

func local(v any) {
	type Local interface{ Method(a string) }
	v.(Local).Method("x")
}
`,
	"api.v2/api.go": `package api

func F(a string) {}
`,
	"user/user.go": `package user

import "api"

func G() { api.None() }
`,
	"far/far.go": `package far

import "user"

func H() { user.G() }
`,
}

// Where an entry that names nothing is reported: in the package itself, in
// its importers, or nowhere because the types can't rule it out.
type sinkPlaces int

const (
	nowhere  sinkPlaces = iota
	own                 // not in importers: the name is unexported, or the type is missing
	everyone            // not in packages that don't import it, such as far
)

func TestSinkErrors(t *testing.T) {
	dir, cleanup, err := analysistest.WriteFiles(sinkErrorFiles)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	for _, tc := range []struct {
		sink   string
		places sinkPlaces
		err    string
	}{
		{"api.F:0", nowhere, ""},
		{"api.F:1", nowhere, ""},
		{"api.F:2", everyone, "no parameter 2,"},
		{"api.Variadic:1", nowhere, ""},
		{"api.Variadic:2", everyone, "no parameter 2,"},
		{"api.Generic:0", nowhere, ""},
		{"api.Generic:1", everyone, "no parameter 1,"},
		{"api.None:0", everyone, "no parameter 0,"},
		{"api.unexported:0", nowhere, ""},
		{"api.unexported:1", own, "no parameter 1,"},
		{"api.missing:0", own, "no such function or method"},
		{"api.Missing:0", everyone, "no such function or method"},
		{"api.Var:0", everyone, "no such function or method"},
		{"api.T:0", everyone, "no such function or method"},

		{"api.T.Method:1", nowhere, ""},
		{"api.T.Method:2", everyone, "no parameter 2,"},
		{"api.T.Value:0", nowhere, ""},
		{"api.T.hidden:0", nowhere, ""},
		{"api.T.hidden:1", own, "no parameter 1,"},
		{"api.T.missing:0", own, "no such function or method"},
		{"api.T.Promoted:1", nowhere, ""},
		{"api.T.Promoted:2", everyone, "no parameter 2,"},
		{"api.T.Base.Promoted:1", nowhere, ""}, // type Base of package "api.T"
		{"api.T.Field:0", everyone, "no such function or method"},
		{"api.T.Missing:0", everyone, "no such function or method"},
		{"api.G.Method:1", nowhere, ""},
		{"api.G.Method:2", everyone, "no parameter 2,"},
		{"api.I.Method:0", nowhere, ""},
		{"api.I.Method:1", everyone, "no parameter 1,"},
		{"api.I.Perform:0", nowhere, ""},
		{"api.I.Perform:1", everyone, "no parameter 1,"},
		{"api.I.Missing:0", everyone, "no such function or method"},
		{"api.lower.Method:0", nowhere, ""},
		{"api.lower.Missing:0", own, "no such function or method"},
		{"api.Alias.Method:1", nowhere, ""},
		{"api.Alias.Missing:1", everyone, "no such function or method"},
		{"api.Foreign.Promoted:1", nowhere, ""},
		{"api.Foreign.Missing:1", everyone, "no such function or method"},
		{"api.Pointer.Method:1", nowhere, ""},
		{"api.Generic2.Method:1", nowhere, ""},
		{"api.Defined.Method:0", nowhere, ""},

		// A package path element is not written in upper case, so these are
		// missing types. Local is declared in functions.
		{"api.Missing.Method:0", own, "no such function or method"},
		{"api.F.Method:0", own, "no such function or method"},
		{"api.Local.Method:0", nowhere, ""},
		{"api.K.Method:0", own, "no such function or method"},          // a type parameter
		{"api.Param.Method:0", own, "no such function or method"},      // a type parameter
		{"api.Performer.Perform:0", own, "no such function or method"}, // dot-imported

		// Package api may be a wrong reading of these.
		{"api.missing.Method:0", nowhere, ""},
		{"api.v2.F:0", nowhere, ""},
		{"api.v3.F:0", nowhere, ""},

		{"apii.F:0", nowhere, ""},
		{"example.com/api.Missing:0", nowhere, ""},
		{"api.F:0,api.Missing:0,api.T.Missing:1", everyone, "no such function or method\n" +
			"sinks entry \"api.T.Missing:1\": no such function or method"},
		{"api.Missing:0,api.Missing:0", everyone, "no such function or method"},
	} {
		a, err := New([]string{tc.sink})
		if err != nil {
			t.Fatal(err)
		}
		for _, res := range analysistest.Run(ignoreErrors{}, dir, a, "api", "user", "far") {
			pkg := res.Action.Package.PkgPath
			want := ""
			if pkg == "api" && (tc.places == own || tc.places == everyone) || pkg == "user" && tc.places == everyone {
				want = tc.err
			}
			got := sinkMessages(res.Action)
			switch {
			case want == "" && got != "":
				t.Errorf("%s in %s: error %q", tc.sink, pkg, got)
			case want != "" && (!strings.Contains(got, want) || !strings.HasPrefix(got, "sinks entry \"")):
				t.Errorf("%s in %s: error %q, want %q", tc.sink, pkg, got, want)
			case strings.Count(got, "\n") != strings.Count(want, "\n"):
				t.Errorf("%s in %s: error %q, want %q", tc.sink, pkg, got, want)
			}
		}
	}
}

// An entry is not reported when both packages it may mean are imported.
func TestSinkErrorsOtherPackage(t *testing.T) {
	dir, cleanup, err := analysistest.WriteFiles(map[string]string{
		"lib/lib.go":       "package lib\n\ntype V2 struct{}\n",
		"lib.V2/lib.go":    "package lib\n\nfunc F(a string) {}\n",
		"both/both.go":     "package both\n\nimport (\n\t_ \"lib\"\n\t_ \"lib.V2\"\n)\n",
		"second/second.go": "package second\n\nimport _ \"lib.V2\"\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	a, err := New([]string{"lib.V2.F:0", "lib.V2.G:0"})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, a, "both", "second")
}

// A package with files of another build is not checked, its imports are.
func TestSinkErrorsOtherBuild(t *testing.T) {
	dir, cleanup, err := analysistest.WriteFiles(map[string]string{
		"lib/lib.go":     "package lib\n",
		"built/built.go": "package built\n\nimport _ \"lib\" // want `sinks entry \"lib.Missing:0\": no such function or method`\n",
		"built/other.go": "//go:build never\n\npackage built\n\nfunc OtherBuild(a string) {}\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	a, err := New([]string{"built.OtherBuild:0", "built.Missing:0", "lib.Missing:0"})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, a, "built")
}

// Each problem is reported once in a package, and an ignore comment at
// one import hides it in the package (a function may exist only on another
// OS).
func TestSinkErrorPositions(t *testing.T) {
	dir, cleanup, err := analysistest.WriteFiles(map[string]string{
		"lib/lib.go":  "package lib\n",
		"once/a.go":   "package once // want \"once.Missing:0\"\n\nimport _ \"lib\" // want \"lib.Missing:0\"\n",
		"once/b.go":   "package once\n\nimport _ \"lib\"\n",
		"hidden/a.go": "package hidden\n\nimport _ \"lib\"\n",
		"hidden/b.go": `package hidden

//cardinalint:ignore lib.Missing is declared on Linux only
import _ "lib"
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	a, err := New([]string{"lib.Missing:0", "once.Missing:0"})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, a, "once", "hidden")
}

// A sink that only test files declare is none: test files are not analyzed.
func TestSinkErrorsTestFiles(t *testing.T) {
	dir, cleanup, err := analysistest.WriteFiles(map[string]string{
		"tested/tested.go":        "package tested\n\ntype T struct{}\n",
		"tested/tested_test.go":   "package tested\n\nfunc F(a string) {}\n\nfunc (T) M(a string) {}\n\ntype U struct{}\n\nfunc (U) M(a string) {}\n",
		"tested/external_test.go": "package tested_test\n\nimport _ \"tested\"\n",
		"user/user.go":            "package user\n\nimport _ \"tested\"\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	for _, tc := range []struct{ sink, want string }{
		{"tested.F:0", "tested tested [tested.test] user"},
		{"tested.T.M:0", "tested tested [tested.test] user"},
		{"tested.U.M:0", "tested tested [tested.test]"}, // a missing type
	} {
		a, err := New([]string{tc.sink})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, res := range analysistest.Run(ignoreErrors{}, dir, a, "tested", "user") {
			if sinkMessages(res.Action) != "" && res.Action.Package.ID != "tested.test" { // the generated test main
				got = append(got, res.Action.Package.ID)
			}
		}
		slices.Sort(got)
		if strings.Join(got, " ") != tc.want {
			t.Errorf("%s: errors in %q, want %q", tc.sink, got, tc.want)
		}
	}
}

// The declarations that the -sinks entries of corpus/repos.json name.
func TestSinkErrorsCorpus(t *testing.T) {
	dir, cleanup, err := analysistest.WriteFiles(map[string]string{
		"github.com/gogf/gf/v2/os/gmetric/gmetric.go": `package gmetric

import "context"

type Option any

type CounterPerformer interface {
	Inc(ctx context.Context, option ...Option)
	Add(ctx context.Context, increment float64, option ...Option)
}

type UpDownCounterPerformer interface {
	Inc(ctx context.Context, option ...Option)
	Dec(ctx context.Context, option ...Option)
	Add(ctx context.Context, increment float64, option ...Option)
}

type HistogramPerformer interface {
	Record(increment float64, option ...Option)
}
`,
		"gofr.dev/pkg/gofr/http/middleware/metrics.go": `package middleware

import "context"

type metrics interface {
	RecordHistogram(ctx context.Context, name string, value float64, labels ...string)
}

type metricsAttrer interface {
	RecordHistogramAttrs(ctx context.Context, name string, value float64, attrs ...any)
}
`,
		"user/user.go": `package user

import (
	_ "github.com/gogf/gf/v2/os/gmetric"
	_ "gofr.dev/pkg/gofr/http/middleware"
)
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	text, err := os.ReadFile(filepath.Join("corpus", "repos.json"))
	if err != nil {
		t.Fatal(err)
	}
	var sinks []string
	for _, part := range strings.Split(string(text), "\"-sinks=")[1:] {
		flag, _, _ := strings.Cut(part, "\"")
		sinks = append(sinks, flag)
	}
	if len(sinks) == 0 {
		t.Fatal("no -sinks in repos.json")
	}
	a, err := New(sinks)
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, a, "github.com/gogf/gf/v2/os/gmetric", "gofr.dev/pkg/gofr/http/middleware", "user")
}

func sinkMessages(act *checker.Action) string {
	var out []string
	for _, d := range act.Diagnostics {
		out = append(out, d.Message)
	}
	return strings.Join(out, "\n")
}

// ignoreErrors drops analysistest's errors about missing want comments.
type ignoreErrors struct{}

func (ignoreErrors) Errorf(string, ...any) {}
