package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const src = `package p

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests *prometheus.CounterVec

func wrapper(s string) {}

func handler(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.Path).Inc()
	wrapper(r.Host)
}
`

const testSrc = `package p

import "net/http"

func testHandler(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.Path).Inc()
}
`

func TestCommand(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "cardinalint")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	dir := t.TempDir()
	stub := filepath.Join(dir, "client_golang")
	if err := os.CopyFS(stub, os.DirFS("../../testdata/src/github.com/prometheus/client_golang")); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.26\n\nrequire github.com/prometheus/client_golang v0.0.0\n\n" +
			"replace github.com/prometheus/client_golang => ./client_golang\n",
		"client_golang/go.mod": "module github.com/prometheus/client_golang\n\ngo 1.26\n",
		"p/p.go":               src,
		"p/p_test.go":          testSrc,
		"clean/clean.go":       "package clean\n",
		"broken/broken.go":     "package broken\n\nvar x int = undefined\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const path = "p.go:14:"
	const host = "p.go:15:"
	for _, tc := range []struct {
		args      string
		exit      int
		want, not []string
	}{
		{"./p", 1, []string{path, "request URL path"}, []string{host, "p_test.go"}},
		{"-sinks=example.com/m/p.wrapper:0 ./p", 1, []string{path, host}, []string{"p_test.go"}},
		{"-json ./p", 0, []string{`"cardinalint"`, path}, []string{host}},
		{"./clean", 0, nil, []string{".go:"}},
		{"./clean ./p", 1, []string{path}, nil},
		{"./broken", 1, []string{"undefined"}, nil},
		{"-sinks=bad ./p", 1, []string{"bad"}, nil},
		{"", 2, []string{"Usage"}, nil},
		{"-help", 2, []string{"Usage"}, nil},
	} {
		cmd := exec.Command(bin, strings.Fields(tc.args)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOPROXY=off")
		out, err := cmd.CombinedOutput()
		exit := 0
		if ee, ok := errors.AsType[*exec.ExitError](err); ok {
			exit = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if exit != tc.exit {
			t.Errorf("%q: exit %d, want %d\n%s", tc.args, exit, tc.exit, out)
		}
		for _, w := range tc.want {
			if !strings.Contains(string(out), w) {
				t.Errorf("%q: no %q in\n%s", tc.args, w, out)
			}
		}
		for _, n := range tc.not {
			if strings.Contains(string(out), n) {
				t.Errorf("%q: unexpected %q in\n%s", tc.args, n, out)
			}
		}
	}
}
