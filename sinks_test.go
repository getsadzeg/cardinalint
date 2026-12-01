package cardinalint

import (
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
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

// Setting the flag again replaces its entries.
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

// Every argument from the index on is a label value.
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
