package main

import (
	"bufio"
	"errors"
	"fmt"
	"go/version"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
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

const wSrc = `package w

import "example.com/m/v"

func F() { v.F() }
`

const vSrc = `package v

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests *prometheus.CounterVec

func F() {}

func handler(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.Path).Inc()
}
`

var bin string // the command

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "cardinalint")
	if err != nil {
		panic(err)
	}
	bin = filepath.Join(dir, "cardinalint")
	out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n%s", err, out)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// module writes a module that uses the stub of client_golang.
func module(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	stub := filepath.Join(dir, "client_golang")
	if err := os.CopyFS(stub, os.DirFS("../../testdata/src/github.com/prometheus/client_golang")); err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) {
		name = filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/m\n\ngo 1.26\n\nrequire github.com/prometheus/client_golang v0.0.0\n\n"+
		"replace github.com/prometheus/client_golang => ./client_golang\n")
	write("client_golang/go.mod", "module github.com/prometheus/client_golang\n\ngo 1.26\n")
	for name, text := range files {
		write(name, text)
	}
	return dir
}

// output runs a command in dir and returns its output and exit code.
func output(t *testing.T, dir string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOPROXY=off")
	out, err := cmd.CombinedOutput()
	if ee, ok := errors.AsType[*exec.ExitError](err); ok {
		return string(out), ee.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(out), 0
}

func TestCommand(t *testing.T) {
	dir := module(t, map[string]string{
		"p/p.go":           src,
		"p/p_test.go":      testSrc,
		"clean/clean.go":   "package clean\n",
		"broken/broken.go": "package broken\n\nvar x int = undefined\n",
		"metrics/metrics.go": "package metrics\n\nfunc emit(name, path string) {}\n\ntype Recorder struct{}\n\n" +
			"func (*Recorder) Observe(name, path string) { emit(name, path) }\n",
		"metrics/metrics_test.go": "package metrics\n",
		"metrics/ext_test.go":     "package metrics_test\n\nimport _ \"example.com/m/metrics\"\n",
		"user/user.go":            "package user\n\nimport _ \"example.com/m/metrics\"\n",
		"user2/user.go":           "package user2\n\nimport _ \"example.com/m/metrics\"\n",
		"far/far.go":              "package far\n\nimport _ \"example.com/m/user\"\n",
	})
	const path = "p.go:14:"
	const host = "p.go:15:"
	const sinkErr = "sinks entry \"example.com"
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
		{"-sinks=example.com/m/p.wraper:0 ./p", 1, []string{path, "p.go:1:1: " + sinkErr, "no such function or method"}, []string{host}},
		{"-sinks=example.com/m/p.wrapper:1 ./p", 1, []string{path, sinkErr, "no parameter 1"}, []string{host}},
		{"-sinks=example.com/m/metrics.Recorder.Observ:0 ./metrics", 1, []string{"metrics.go:1:1: " + sinkErr}, nil},
		{"-sinks=example.com/m/metrics.Recorder.Observ:1 ./user", 1, []string{"user.go:3:8: " + sinkErr}, []string{"metrics.go"}},
		{"-sinks=example.com/m/metrics.Recorder.Observ:1 ./user", 1, []string{sinkErr}, nil}, // cached
		{"-json -sinks=example.com/m/metrics.Recorder.Observ:1 ./user", 0, []string{`"cardinalint"`, `sinks entry \"example.com`}, nil},
		{"-sinks=example.com/m/metrics.Recorder.Observ:1 ./user ./user2 ./far", 1, []string{"user.go:3:8: " + sinkErr, "user2", sinkErr}, nil},
		{"-sinks=example.com/m/metrics.Recorder.Observ:1 ./clean ./far", 0, nil, []string{sinkErr}},
		{"-sinks=example.com/m/metrics.Recorder.Observe:1,example.com/m/metrics.emit:1 ./metrics ./user ./far", 0, nil, []string{sinkErr}},
		{"-sinks=example.com/m/metrix.Recorder.Observ:1 ./...", 1, []string{path}, []string{sinkErr}},
		{"", 2, []string{"Usage"}, nil},
		{"-help", 2, []string{"Usage", "-sinks", "argIndex", "//cardinalint:ignore <reason>"}, []string{"go doc"}},
	} {
		out, exit := output(t, dir, append([]string{bin}, strings.Fields(tc.args)...)...)
		if exit != tc.exit {
			t.Errorf("%q: exit %d, want %d\n%s", tc.args, exit, tc.exit, out)
		}
		for _, w := range tc.want {
			if !strings.Contains(out, w) {
				t.Errorf("%q: no %q in\n%s", tc.args, w, out)
			}
		}
		if n, want := strings.Count(out, sinkErr), strings.Count(strings.Join(tc.want, ""), sinkErr); n != want {
			t.Errorf("%q: %d sinks errors, want %d\n%s", tc.args, n, want, out)
		}
		for _, n := range tc.not {
			if strings.Contains(out, n) {
				t.Errorf("%q: unexpected %q in\n%s", tc.args, n, out)
			}
		}
	}
}

// A package analyzed for an importer first must still be reported when it
// is named itself.
func TestDependencyFirst(t *testing.T) {
	out, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		t.Fatal(err)
	}
	if v := strings.Fields(string(out))[0]; version.IsValid(v) && version.Compare(v, "go1.26.10") < 0 {
		t.Skip(v + " is too old")
	}
	dir := module(t, map[string]string{"v/v.go": vSrc, "w/w.go": wSrc})
	if out, exit := output(t, dir, bin, "./w"); exit != 0 || out != "" {
		t.Errorf("./w: exit %d\n%s", exit, out)
	}
	if out, exit := output(t, dir, bin, "./v"); exit != 1 || !strings.Contains(out, "v.go:14:") {
		t.Errorf("./v: exit %d\n%s", exit, out)
	}
}

func TestVetTool(t *testing.T) {
	dir := module(t, map[string]string{"p/p.go": src})
	out, exit := output(t, dir, "go", "vet", "-vettool="+bin, "-json", "-sinks=example.com/m/p.wrapper:0", "./p")
	if exit != 0 || !strings.Contains(out, `"cardinalint"`) || !strings.Contains(out, "p.go:15:") {
		t.Errorf("exit %d\n%s", exit, out)
	}
}

// fakeGo puts a go command first on PATH: go env prints the version, and
// anything else runs the shell code.
func fakeGo(t *testing.T, version, code string) {
	t.Helper()
	t.Setenv("FAKE_GOVERSION", version)
	fakeGoScript(t, "if [ \"$1\" = env ]; then echo \"$FAKE_GOVERSION\"; exit; fi\n"+code+"\n")
}

func fakeGoScript(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

const vet = `echo "ran $*"; exit 3`

func TestGoVersion(t *testing.T) {
	fakeGo(t, "", vet)
	built := strings.Fields(runtime.Version())[0]
	tooOld, tooNew := "needs go1.26.10 or newer", "reinstall cardinalint with"
	for _, tc := range []struct{ version, want string }{
		{"go1.25.12", tooOld},
		{"go1.26.0", tooOld},
		{"go1.26rc1", tooOld},
		{"go1.26.9", tooOld},
		{"go1.26.9 X:nodwarf5", tooOld},
		{"go1.26.9-custom", tooOld},
		{"go1.26.10", ""},
		{"go1.26.10 X:nodwarf5", ""},
		{"go1.26.10-custom", ""},
		{version.Lang(built) + ".99", ""},
		{"go1.99rc1", tooNew},
		{"go1.99.0", tooNew},
		{"go1.99-devel_0123456 Mon Jan 1 00:00:00 2029 +0000", tooNew},
		{"devel go1.99-0123456 Mon Jan 1 00:00:00 2029 +0000", ""},
		{"custom", ""},
	} {
		t.Run(tc.version, func(t *testing.T) {
			t.Setenv("FAKE_GOVERSION", tc.version)
			out, exit := output(t, t.TempDir(), bin, "./p")
			if tc.want == "" {
				if want := "ran vet -vettool=" + bin + " ./p\n"; exit != 3 || out != want {
					t.Errorf("exit %d, want 3 and %s\n%s", exit, want, out)
				}
				return
			}
			found := strings.Fields(tc.version)[0]
			if exit != 2 || strings.Count(out, "\n") != 1 || !strings.Contains(out, found) || !strings.Contains(out, tc.want) {
				t.Errorf("exit %d, want 2 and one line with %q and %q\n%s", exit, found, tc.want, out)
			}
			if tc.want == tooNew && !strings.Contains(out, built) {
				t.Errorf("no %q in\n%s", built, out)
			}
		})
	}
}

// The go command's own error and exit code are passed on.
func TestGoEnvFails(t *testing.T) {
	fakeGoScript(t, "echo no toolchain >&2; exit 4\n")
	if out, exit := output(t, t.TempDir(), bin, "./p"); exit != 4 || out != "no toolchain\n" {
		t.Errorf("exit %d\n%s", exit, out)
	}
}

func TestSpaceInPath(t *testing.T) {
	spaced := filepath.Join(t.TempDir(), "sp ace", "cardinalint")
	if err := os.CopyFS(filepath.Dir(spaced), os.DirFS(filepath.Dir(bin))); err != nil {
		t.Fatal(err)
	}
	out, exit := output(t, module(t, map[string]string{"p/p.go": src}), spaced, "./p")
	if exit != 2 || strings.Count(out, "\n") != 1 || !strings.Contains(out, "sp ace") || !strings.Contains(out, "space in its path") {
		t.Errorf("exit %d\n%s", exit, out)
	}
}

func TestBadSinks(t *testing.T) {
	fakeGo(t, "go1.26.10", vet)
	dir := t.TempDir()
	for _, args := range [][]string{
		{"-sinks=bad", "./p"},
		{"--sinks=bad", "./p"},
		{"-sinks", "bad", "./p"},
		{"-json", "--sinks", "bad", "./p"},
	} {
		out, exit := output(t, dir, append([]string{bin}, args...)...)
		if exit != 2 || strings.Count(out, "\n") != 1 || !strings.Contains(out, `"bad"`) {
			t.Errorf("%q: exit %d\n%s", args, exit, out)
		}
	}
	for _, args := range [][]string{
		{"-sinks=a/b.F:0", "./p"},
		{"--sinks", "a/b.F:0", "./p"},
		{"-sinks=", "./p"},
		{"./p", "-sinks"},
		{"--", "-sinks=bad"},
	} {
		out, exit := output(t, dir, append([]string{bin}, args...)...)
		if want := "ran vet -vettool=" + bin + " " + strings.Join(args, " ") + "\n"; exit != 3 || out != want {
			t.Errorf("%q: exit %d, want 3 and %s\n%s", args, exit, want, out)
		}
	}
}

// Stopping the command stops go vet.
func TestTerminate(t *testing.T) {
	fakeGo(t, "go1.26.10", "echo $$; exec sleep 60")
	cmd := exec.Command(bin, "./p")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var pid int
	if _, err := fmt.Fscan(bufio.NewReader(stdout), &pid); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Error("exit 0 after SIGTERM")
	}
	vet, err := os.FindProcess(pid)
	if err != nil {
		t.Fatal(err)
	}
	if vet.Signal(syscall.Signal(0)) == nil {
		t.Error("go vet is still running")
		vet.Kill()
	}
}
