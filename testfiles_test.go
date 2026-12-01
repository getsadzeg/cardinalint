package cardinalint_test

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"

	"github.com/getsadzeg/cardinalint"
)

type testFileForm struct{ name, code, test string }

// testFileForms are packages whose test file reaches into the package's code.
var testFileForms = []testFileForm{
	{"struct literal", `
type cfg struct{ name string }
func use(c cfg) { requests.WithLabelValues(c.name).Inc() }
`, `
var req http.Request
var a = cfg{name: req.Host}
`},
	{"pointer literal", `
type cfg struct{ name string }
func use(c *cfg) { requests.WithLabelValues(c.name).Inc() }
`, `
var req http.Request
var a = &cfg{name: req.Host}
`},
	{"table", `
type cfg struct{ name string }
func use(c cfg) { requests.WithLabelValues(c.name).Inc() }
`, `
var req http.Request
var cases = []cfg{{name: req.Host}}
`},
	{"positional literal", `
type cfg struct{ name string }
func use(c cfg) { requests.WithLabelValues(c.name).Inc() }
`, `
var req http.Request
var cases = map[string]cfg{"a": {req.Host}}
`},
	{"function as a value", `
func handle(r *http.Request) { requests.WithLabelValues(r.Host).Inc() }
func send() { r, _ := http.NewRequest("GET", "/", nil); handle(r) }
`, `
var x any = handle
`},
	{"hook", `
var hook = func(s string) string { requests.WithLabelValues(s).Inc(); return s }
`, `
var req http.Request
var _ = hook(req.Host)
`},
	{"hook declared without a value", `
var hook func(s string) string
func record(s string) string { requests.WithLabelValues(s).Inc(); return s }
func init() { hook = record }
`, `
var req http.Request
var a, b = hook(req.Host), hook(req.URL.Path)
`},
	{"allowlist alias", `
var allowed = map[string]bool{"/a": true}
func handle(w http.ResponseWriter, r *http.Request) {
	if p := r.URL.Path; allowed[p] { requests.WithLabelValues(p).Inc() }
}
`, `
var alias = allowed
`},
	{"allowlist in a table", `
var allowed = map[string]bool{"/a": true}
func handle(w http.ResponseWriter, r *http.Request) {
	if p := r.URL.Path; allowed[p] { requests.WithLabelValues(p).Inc() }
}
`, `
var tables = []map[string]bool{allowed}
`},
	{"variable set by init", `
var current string
func use() { requests.WithLabelValues(current).Inc() }
`, `
func init() { var r http.Request; current = r.Host }
`},
	{"exported function", `
type state struct{ name string }
var s state
func Name() string { return s.name }
func Record(label string) { requests.WithLabelValues(label).Inc() }
`, `
func testName() { var r http.Request; s.name = r.Host; Record(Name()) }
func Helper(r *http.Request) string { return r.Host }
`},
	{"only called by tests", `
func handle(r *http.Request) { requests.WithLabelValues(r.Host).Inc() }
func record(s string) { requests.WithLabelValues(s).Inc() }
`, `
func test() {
	r, _ := http.NewRequest("GET", "/", nil)
	handle(r)
	record(r.Host)
}
`},
	{"method added to a type", `
type T struct{ name string }
func (t T) record() { requests.WithLabelValues(t.name).Inc() }
func use(v any) { if s, ok := v.(interface{ Set(string) }); ok { s.Set("x") } }
`, `
func (t *T) Set(r *http.Request) { t.name = r.Host }
`},
	{"builtin shadowed", `
func handle(w http.ResponseWriter, r *http.Request) { requests.WithLabelValues(min(r.Host, "z")).Inc() }
`, `
func min(a, b string) string { return "fixed" }
`},
	{"builtin shadowed by a source", `
func handle(w http.ResponseWriter, r *http.Request) { requests.WithLabelValues(min("a", "z")).Inc() }
`, `
func min(a, b string) string { var r http.Request; return r.Host }
`},
	{"type shadowed", `
func handle(w http.ResponseWriter, r *http.Request) { requests.WithLabelValues(string(r.Host)).Inc() }
`, `
type any = int
type byte = int
`},
	{"promoted method shadowed", `
type base struct{ name string }
func (b *base) label() string { return b.name }
type server struct{ *base }
func (s server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.name = r.Host
	requests.WithLabelValues(s.label()).Inc()
}
`, `
func (server) label() string { return "fixed" }
`},
	{"generic function", `
func record[T ~string](v T) { requests.WithLabelValues(string(v)).Inc() }
func use() { record("a") }
`, `
var req http.Request
var _ = func() int { record(req.Host); return 0 }()
`},
}

// moreTestFileForms were written after the code they test.
var moreTestFileForms = []testFileForm{
	{"method value", `
type T struct{ name string }
func (t *T) set(s string) { t.name = s }
func (t *T) record() { requests.WithLabelValues(t.name).Inc() }
var shared T
func use() { shared.record() }
`, `
var req http.Request
var set = shared.set
func init() { set(req.Host) }
`},
	{"closure writes", `
var labels = map[string]string{}
func use() { requests.WithLabelValues(labels["a"]).Inc() }
`, `
var _ = func() bool { var r http.Request; labels["a"] = r.Host; return true }()
`},
	{"allowlist written", `
var allowed = map[string]bool{"/a": true}
func handle(w http.ResponseWriter, r *http.Request) {
	if p := r.URL.Path; allowed[p] { requests.WithLabelValues(p).Inc() }
}
`, `
func init() { var r http.Request; allowed[r.Host] = true }
func reset(m map[string]bool) { allowed = m }
`},
	{"append builtin shadowed", `
func handle(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(append([]string{}, r.Host)...).Inc()
}
`, `
func append(a []string, b ...string) []string { return nil }
`},
	{"string shadowed in a conversion", `
type host []byte
func handle(w http.ResponseWriter, r *http.Request) { h := host(r.Host); requests.WithLabelValues(string(h)).Inc() }
`, `
type error = interface{ Error() string }
var nilError error
`},
	{"constant shadowed", `
func label(r *http.Request) string { if true { return "a" }; return r.Host }
func handle(w http.ResponseWriter, r *http.Request) { requests.WithLabelValues(label(r)).Inc() }
`, `
var true = 1 == 1
`},
	{"interface made satisfied", `
type labeler interface{ Label() string }
type T struct{ *http.Request }
func (t T) Name() string { return t.Host }
func Use(v any) { if l, ok := v.(labeler); ok { requests.WithLabelValues(l.Label()).Inc() }; requests.WithLabelValues(T{}.Name()).Inc() }
`, `
func (t T) Label() string { return t.Host }
var _ labeler = T{}
var _ = Use
`},
	{"exported method shadowing a promoted source", `
type T struct{ *http.Request }
func (t T) handle() { requests.WithLabelValues(t.Referer()).Inc() }
func Label(t T) string { return t.Referer() }
`, `
func (t T) Referer() string { return "fixed" }
`},
	{"generic type instance", `
type box[T any] struct{ v T }
func (b *box[T]) get() T { return b.v }
var b box[string]
func use() { requests.WithLabelValues(b.get()).Inc() }
`, `
var req http.Request
var other = box[string]{v: req.Host}
func init() { b.v = other.get() }
`},
	{"test only import of a framework", `
func Record(s string) { requests.WithLabelValues(s).Inc() }
func caller() { Record("a") }
`, `
var request http.Request
var _, _ = request.Cookie(request.Host)
var tests = []struct{ f func(string); s string }{{Record, request.Host}}
func init() { for _, t := range tests { t.f(t.s) } }
`},
}

const formHead = `package p

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "r"}, []string{"label"})

var _ http.Handler

`

// TestTestFileForms checks that forms of test code that would reach
// production code do not change the warnings and facts on it.
func TestTestFileForms(t *testing.T) { testTestFileForms(t, testFileForms) }

func TestMoreTestFileForms(t *testing.T) { testTestFileForms(t, moreTestFileForms) }

func testTestFileForms(t *testing.T, forms []testFileForm) {
	t.Helper()
	files := stubs(t)
	var pkgs []string
	for i, f := range forms {
		pkg := fmt.Sprintf("p%d", i)
		pkgs = append(pkgs, pkg)
		files[pkg+"/p.go"] = formHead + f.code
	}
	without := outcomes(t, files, pkgs)
	for i, f := range forms {
		files[pkgs[i]+"/p_test.go"] = "package p\n\nimport \"net/http\"\n\nvar _ http.Handler\n" + f.test
	}
	with := outcomes(t, files, pkgs)
	for i, f := range forms {
		t.Run(f.name, func(t *testing.T) { compareOutcomes(t, without[pkgs[i]], with[pkgs[i]]) })
	}
}

// TestTestFilesChangeNothing gives every case package a test file that uses
// each of its functions and variables.
func TestTestFilesChangeNothing(t *testing.T) {
	files := stubs(t)
	byDir := map[string]string{} // directory → test file
	var pkgs []string
	for name, src := range files {
		dir := filepath.ToSlash(filepath.Dir(name))
		if strings.HasSuffix(name, "_test.go") {
			delete(files, name)
			continue
		}
		if !slices.Contains(cases, dir) {
			continue
		}
		if byDir[dir] == "" {
			pkgs = append(pkgs, dir)
		}
		byDir[dir] += usesOf(t, name, src, byDir[dir] == "")
	}
	slices.Sort(pkgs)
	without := outcomes(t, files, pkgs)
	for dir, src := range byDir {
		files[dir+"/uses_test.go"] = src
	}
	with := outcomes(t, files, pkgs)
	for _, pkg := range pkgs {
		t.Run(pkg, func(t *testing.T) { compareOutcomes(t, without[pkg], with[pkg]) })
	}
}

// usesOf returns test code that copies every variable and function of a file,
// with the head of the test file when the file is the first of its package.
func usesOf(t *testing.T, name, src string, first bool) string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if first {
		fmt.Fprintf(&b, "package %s\n\nimport \"net/http\"\n\nvar testReq http.Request\n", f.Name.Name)
	}
	use := func(id *ast.Ident) {
		if id.Name != "_" && id.Name != "init" && id.Name != "main" {
			fmt.Fprintf(&b, "var test_%s any = %[1]s\nvar tests_%[1]s = []any{%[1]s, testReq.Host}\n", id.Name)
		}
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv != nil || d.Type.TypeParams != nil {
				continue
			}
			use(d.Name)
			if call, ok := stringCall(d); ok {
				fmt.Fprintf(&b, "func init() { %s }\n", call)
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				s, ok := s.(*ast.ValueSpec)
				if !ok || d.Tok != token.VAR {
					continue
				}
				for _, id := range s.Names {
					use(id)
					if typ, ok := s.Type.(*ast.Ident); ok && typ.Name == "string" && id.Name != "_" {
						fmt.Fprintf(&b, "func init() { %s = testReq.Host }\n", id.Name)
					}
				}
			}
		}
	}
	return b.String()
}

// stringCall returns a call that passes request data to a function that
// only takes strings.
func stringCall(d *ast.FuncDecl) (string, bool) {
	var args []string
	for _, p := range d.Type.Params.List {
		if typ, ok := p.Type.(*ast.Ident); !ok || typ.Name != "string" {
			return "", false
		}
		for range p.Names {
			args = append(args, "testReq.Host")
		}
	}
	return fmt.Sprintf("%s(%s)", d.Name.Name, strings.Join(args, ", ")), len(args) > 0 && d.Name.Name != "_"
}

// stubs returns the files under testdata/src.
func stubs(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	root := filepath.Join(analysistest.TestData(), "src")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		files[filepath.ToSlash(rel)] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// outcomes returns the warnings and exported facts of each package, test
// variants included.
func outcomes(t *testing.T, files map[string]string, pkgs []string) map[string][]string {
	t.Helper()
	dir, cleanup, err := analysistest.WriteFiles(files)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	out := map[string][]string{}
	for _, res := range analysistest.Run(ignoreErrors{}, dir, cardinalint.Analyzer, pkgs...) {
		pkg := res.Action.Package
		if res.Err != nil {
			t.Errorf("%s: %v", pkg.ID, res.Err)
		}
		// The variant with the test files replaces the package.
		if _, seen := out[pkg.PkgPath]; seen && pkg.ID == pkg.PkgPath {
			continue
		}
		lines := []string{}
		posn := func(pos token.Pos) string {
			p := pkg.Fset.Position(pos)
			p.Filename = filepath.Base(p.Filename)
			return p.String()
		}
		for _, d := range res.Diagnostics {
			lines = append(lines, posn(d.Pos)+": "+d.Message)
		}
		for _, dep := range res.Action.Deps {
			if dep.Analyzer.Name == "cardinalintflow" && dep.Package == pkg {
				lines = append(lines, factLines(dep, posn)...)
			}
		}
		slices.Sort(lines)
		out[pkg.PkgPath] = lines
	}
	for _, pkg := range pkgs {
		if out[pkg] == nil {
			t.Errorf("%s: not analyzed", pkg)
		}
	}
	return out
}

func factLines(act *checker.Action, posn func(token.Pos) string) []string {
	var out []string
	for _, f := range act.AllObjectFacts() {
		if f.Object.Pkg() == act.Package.Types {
			out = append(out, fmt.Sprintf("%s: fact %s: %v", posn(f.Object.Pos()), f.Object.Name(), f.Fact))
		}
	}
	return out
}

func compareOutcomes(t *testing.T, without, with []string) {
	t.Helper()
	counts := map[string]int{}
	for _, l := range without {
		counts[l]++
	}
	for _, l := range with {
		counts[l]--
	}
	for _, l := range slices.SortedFunc(maps.Keys(counts), cmp.Compare) {
		if counts[l] > 0 {
			t.Errorf("lost with test files: %s", l)
		} else if counts[l] < 0 {
			t.Errorf("only with test files: %s", l)
		}
	}
}
