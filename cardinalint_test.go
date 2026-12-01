package cardinalint_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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
	"crosspkg/caller",

	// Not sources, or bounded.
	"guards",
	"outgoing",
	"unknown_origin",
	"wrappers_noconfig",

	"messages",
	"suppression",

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
