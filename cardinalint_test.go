package cardinalint_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/getsadzeg/cardinalint"
)

// Case packages under testdata/src, analyzed without -sinks.
// testdata/CASES.md lists every case.
var cases = []string{
	// Sources per framework.
	"nethttp",
	"gorilla",
	"chi",
	"gin",
	"echo",
	"fasthttp",
	"fiber",
	"gf",

	// Request data beyond path and host: path parameters, headers
	// (and gRPC incoming metadata), client IP.
	"pathparams",
	"headers",
	"grpcmetadata",
	"clientip",

	// Sinks.
	"prometheusapis",
	"otel",
	"spans",

	// Tracking inside one package.
	"tracking_locals",
	"tracking_globals",
	"tracking_values",
	"tracking_writes",
	"tracking_recursion",
	"tracking_funcs",
	"tracking_calls",
	"tracking_maps",
	"tracking_slices",
	"tracking_fields",
	"tracking_closures",
	"branches",
	"writethrough",

	// Tracking across packages through concrete functions and methods
	// (go/analysis facts). Each package is its own root here; the helper
	// packages are also analyzed as dependencies of crosspkg/caller.
	"crosspkg/reqinfo",
	"crosspkg/metrics",
	"crosspkg/requests",
	"crosspkg/caller",

	// Not sources, or bounded.
	"guards",
	"outgoing",
	"request_origin",
	"unknown_origin",
	"wrappers_noconfig",

	"messages",
	"suppression",
	"testfiles",

	// Real bugs from the study that need no configuration.
	"realbugs/bifrost",
	"realbugs/echocontrib",
	"realbugs/ginprometheus",
	"realbugs/gf",
	"realbugs/dskit/middleware", // label read in realbugs/dskit/clusterutil

	// Guarded false positives from the study.
	"fpguards/sei",
	"fpguards/scion",
	"fpguards/bloodhound",
	"fpguards/fiberprometheus",
}

func TestCases(t *testing.T) {
	for _, pkg := range cases {
		t.Run(pkg, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), cardinalint.Analyzer, pkg)
		})
	}
}

// TestWantsNameValues checks that every expected warning names its whole set
// of values: a pattern that leaves the start or the end of the set open would
// also match a warning that names too few or too many.
func TestWantsNameValues(t *testing.T) {
	pattern := regexp.MustCompile("`[^`]*`|\"(?:[^\"\\\\]|\\\\.)*\"")
	err := filepath.WalkDir(filepath.Join(analysistest.TestData(), "src"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".go" {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(src), "\n") {
			_, want, ok := strings.Cut(line, "// want ")
			if !ok {
				continue
			}
			for _, p := range pattern.FindAllString(want, -1) {
				p = p[1 : len(p)-1]
				if p == "cardinalint:ignore needs a reason" {
					continue
				}
				if !strings.Contains(p, "value comes from ") || !strings.HasSuffix(p, "$") {
					t.Errorf("%s:%d: %q does not name the whole set of values", path, i+1, p)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// sinks declares wrapper sinks for the packages in TestSinksFlag.
const sinks = "gofr.dev/pkg/gofr/container.Metrics.RecordHistogram:3," +
	"gofr.dev/pkg/gofr/container.Metrics.IncrementCounter:2," +
	"wrappers.recorder.Observe:1," +
	"wrappers.emit:1," +
	"realbugs/gofr.metrics.RecordHistogram:3," +
	"realbugs/lunar.metricsRecorder.RecordAPICall:1"

func TestSinksFlag(t *testing.T) {
	setFlag(t, "sinks", sinks)
	for _, pkg := range []string{"wrappers", "realbugs/gofr", "realbugs/lunar"} {
		t.Run(pkg, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), cardinalint.Analyzer, pkg)
		})
	}
}

// Directives are also tested here: gofmt would change these in a case file.
func TestIgnoreDirective(t *testing.T) {
	const head = `package p

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "r"}, []string{"label"})

func handler(w http.ResponseWriter, r *http.Request) {
`
	tests := []struct{ name, above, same, reports string }{
		{"none", "", "", "warning"},
		{"reason", "//cardinalint:ignore fixed by the proxy", "", ""},
		{"reason on the same line", "", "//cardinalint:ignore fixed by the proxy", ""},
		{"tab", "//cardinalint:ignore\tfixed by the proxy", "", ""},
		{"only blanks", "//cardinalint:ignore \t ", "", "reason warning"},
		{"nothing", "//cardinalint:ignore", "", "reason warning"},
		{"other directive", "//cardinalint:ignored fixed by the proxy", "", "warning"},
		{"not a directive", "// cardinalint:ignore fixed by the proxy", "", "warning"},
		{"below", "", "\n//cardinalint:ignore fixed by the proxy", "warning"},
		{"block comment", "/*cardinalint:ignore fixed by the proxy*/", "", "warning"},
		{"after a block comment", "", "/* a */ //cardinalint:ignore fixed by the proxy", ""},
		{"block comment above", "//cardinalint:ignore fixed by the proxy\n/* two\nlines */", "", ""},
		{"block comment in front", "//cardinalint:ignore for the next line\n/* a */ requests.WithLabelValues(\"x\").Inc()", "", "warning"},
		{"blank line", "//cardinalint:ignore fixed by the proxy\n", "", "warning"},
		{"above of two on a line", "//cardinalint:ignore the first\nrequests.WithLabelValues(\"x\").Inc(); requests.WithLabelValues(r.Host).Inc()", "", "warning warning"},
		{"end of two on a line", "requests.WithLabelValues(r.Host).Inc();", "; requests.WithLabelValues(\"x\").Inc() //cardinalint:ignore the last", "warning warning"},
		{"one-line body", "func() { requests.WithLabelValues(r.Host).Inc() }() //cardinalint:ignore the call", "//cardinalint:ignore fixed by the proxy", ""},
		{"one-line body above", "//cardinalint:ignore the call\nfunc() { requests.WithLabelValues(r.Host).Inc() }()", "//cardinalint:ignore fixed by the proxy", ""},
		{"one-line body as an argument", "http.HandleFunc(\"/\", func(http.ResponseWriter, *http.Request) { requests.WithLabelValues(r.Host).Inc() }) //cardinalint:ignore the call", "//cardinalint:ignore fixed by the proxy", ""},
		{"one-line body on the first line", "http.HandleFunc(\"/\", func(http.ResponseWriter, *http.Request) { requests.WithLabelValues(r.Host).Inc() },\n) //cardinalint:ignore the call", "//cardinalint:ignore fixed by the proxy", ""},
		{"one-line body below", "//cardinalint:ignore the call\nhttp.HandleFunc(\"/\",\nfunc(http.ResponseWriter, *http.Request) { requests.WithLabelValues(r.Host).Inc() })", "//cardinalint:ignore fixed by the proxy", "warning"},
		{"longer body", "func() {\nrequests.WithLabelValues(r.Host).Inc()\n}() //cardinalint:ignore the call", "//cardinalint:ignore fixed by the proxy", "warning"},
		{"one-line function", "", "}\n\nfunc g(r *http.Request) { requests.WithLabelValues(r.Host).Inc() } //cardinalint:ignore the function\n\nfunc h(r *http.Request) {", "warning"},
		{"label with an empty statement", "//cardinalint:ignore the label\n{ goto a; a: }", "", "warning"},
		{"line directive between", "//cardinalint:ignore fixed by the proxy\n//line gen.y:50", "", ""},
		{"line directive hides a gap", "//cardinalint:ignore too far\n\n//line p.go:14", "", "warning"},
		{"CRLF", "//cardinalint:ignore fixed by the proxy\r", "\r", ""},
		{"CRLF and no reason", "//cardinalint:ignore\r", "\r", "reason warning"},
		{"CRLF and a longer comment", "//cardinalint:ignore fixed by the proxy\r\n// always\r", "\r", ""},
	}
	const stub = "github.com/prometheus/client_golang/prometheus/prometheus.go"
	b, err := os.ReadFile(filepath.Join(analysistest.TestData(), "src", stub))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{stub: string(b)}
	var pkgs []string
	for i, tc := range tests {
		pkg := fmt.Sprintf("p%d", i)
		pkgs = append(pkgs, pkg)
		src := head + tc.above + "\n\trequests.WithLabelValues(r.Host).Inc() " + tc.same + "\n}\n"
		files[pkg+"/p.go"] = src
		// The same lines of another file.
		files[pkg+"/q.go"] = "package p\n" + strings.Repeat("//cardinalint:ignore not for p.go\n", strings.Count(src, "\n"))
	}
	dir, cleanup, err := analysistest.WriteFiles(files)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	got := map[string][]string{}
	analyzed := map[string]bool{}
	for _, res := range analysistest.Run(ignoreErrors{}, dir, cardinalint.Analyzer, pkgs...) {
		pkg := res.Pass.Pkg.Path()
		analyzed[pkg] = true
		for _, d := range res.Diagnostics {
			report := "warning"
			if strings.Contains(d.Message, "needs a reason") {
				report = "reason"
			}
			got[pkg] = append(got[pkg], report)
		}
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !analyzed[pkgs[i]] {
				t.Fatal("not analyzed")
			}
			slices.Sort(got[pkgs[i]])
			if reports := strings.Join(got[pkgs[i]], " "); reports != tc.reports {
				t.Errorf("reports %q, want %q", reports, tc.reports)
			}
		})
	}
}

// ignoreErrors drops analysistest's errors about missing want comments.
type ignoreErrors struct{}

func (ignoreErrors) Errorf(string, ...any) {}

// setFlag sets an analyzer flag for one test and restores it afterwards.
func setFlag(t *testing.T, name, value string) {
	t.Helper()
	f := cardinalint.Analyzer.Flags.Lookup(name)
	if f == nil {
		t.Fatalf("analyzer has no -%s flag", name)
	}
	old := f.Value.String()
	if err := cardinalint.Analyzer.Flags.Set(name, value); err != nil {
		t.Fatalf("set -%s: %v", name, err)
	}
	t.Cleanup(func() {
		if err := cardinalint.Analyzer.Flags.Set(name, old); err != nil {
			t.Errorf("restore -%s: %v", name, err)
		}
	})
}
