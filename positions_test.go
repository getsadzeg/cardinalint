package cardinalint_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/getsadzeg/cardinalint"
)

// positionMetrics is the package of the helpers in wrapperForms.
const positionMetrics = `package metrics

import "github.com/prometheus/client_golang/prometheus"

var vec = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "m"}, []string{"label"})

func Record[T ~string](v T) { vec.WithLabelValues(string(v)).Inc() }

func Pair[K, V ~string](k K, v V) { vec.WithLabelValues(string(k)).Inc() }

type Counter[T ~string] struct{}

func (c *Counter[T]) Observe(v T) { vec.WithLabelValues(string(v)).Inc() }

type M struct{}

func (m *M) Observe(v string) { vec.WithLabelValues(v).Inc() }

func (m *M) Count(v string) { vec.WithLabelValues(v).Inc() }

type Label string

func (l Label) Record() { vec.WithLabelValues(string(l)).Inc() }

func (l Label) All(yield func(int) bool) { vec.WithLabelValues(string(l)).Inc() }

type Observer interface{ Observe(v string) }

func Each(f any) {}
`

type wrapperForm struct {
	name, decls, body string
	messages          []string
}

// wrapperForms are handlers whose labels are recorded in functions that only
// exist in the SSA form. Warnings are expected at each "@", with
// the messages in order (all of them at a single "@").
var wrapperForms = []wrapperForm{
	{"generic function", "", `metrics.Record@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.Record"}},
	{"explicit type argument", "", `metrics.Record[string]@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.Record"}},
	{"two calls", "", `metrics.Record@(r.Host)
	metrics.Record@(r.URL.Path)
	metrics.Record("fixed")`, []string{
		"Host (r.Host), passed to a label in metrics.Record",
		"URL path (r.URL.Path), passed to a label in metrics.Record"}},
	{"two values in one call", "", `p := r.Host
	if len(p) > 9 {
		p = r.URL.Path
	}
	metrics.Record@(p)`, []string{"Host (r.Host), request URL path (r.URL.Path), passed to a label in metrics.Record"}},
	{"parameter that is not a label", "", `metrics.Pair("fixed", r.Host)
	metrics.Pair@(r.Host, r.URL.Path)`, []string{"Host (r.Host), passed to a label in metrics.Pair"}},
	{"generic type", "var c metrics.Counter[string]", `c.Observe@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.Counter.Observe"}},
	{"generic function as a value", "", `f := metrics.Record[string]
	f@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.Record"}},
	{"method of a generic type as a value", "var c metrics.Counter[string]", `f := c.Observe
	f@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.Counter.Observe"}},
	{"method expression of a generic type", "var c metrics.Counter[string]", `f := (*metrics.Counter[string]).Observe
	f@(&c, r.Host)`, []string{"Host (r.Host), passed to a label in metrics.Counter.Observe"}},
	{"vec method as a value", "", `f := requests.WithLabelValues
	f@(r.Host).Inc()`, []string{"Host (r.Host)"}},
	{"vec method expression", "", `f := (*prometheus.CounterVec).WithLabelValues
	f@(requests, r.Host).Inc()`, []string{"Host (r.Host)"}},
	{"helper method as a value", "var m metrics.M", `f := m.Observe
	f@(r.Host)
	f("fixed")`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"package-level value", "var m metrics.M\nvar observe = m.Observe", `observe@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"value in a field", "type server struct{ observe func(string) }\nvar m metrics.M\nvar s = &server{observe: m.Observe}", `s.observe@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"value passed to a function", "var m metrics.M\nfunc apply(f func(string), s string) {\n\tf@(s)\n}", `apply(m.Observe, r.Host)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"promoted method", "type server struct{ metrics.M }\nvar s server", `f := s.Observe
	f@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"promoted method expression", "type server struct{ *metrics.M }\nvar s server", `f := server.Observe
	f@(s, r.Host)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"go", "", `@go metrics.Record(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.Record"}},
	{"defer", "var m metrics.M", `f := m.Observe
	@defer f(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"function literal", "", `func() {
		metrics.Record@(r.Host)
	}()`, []string{"Host (r.Host), passed to a label in metrics.Record"}},
	{"receiver", "", `f := metrics.Label(r.Host).@Record
	f()
	f()`, []string{"Host (r.Host), passed to a label in metrics.Label.Record"}},
	{"receiver of a value given away", "", `metrics.Each(metrics.Label(r.Host).@Record)`, []string{"Host (r.Host), passed to a label in metrics.Label.Record"}},
	{"receiver of an iterator", "", `for range metrics.Label(r.Host).@All {
	}`, []string{"Host (r.Host), passed to a label in metrics.Label.All"}},
	{"receiver of a method expression", "", `f := metrics.Label.Record
	f@(metrics.Label(r.Host))`, []string{"Host (r.Host), passed to a label in metrics.Label.Record"}},
	{"embedded receiver", "type server struct{ metrics.Label }", `f := server.Record
	f@(server{metrics.Label(r.Host)})`, []string{"Host (r.Host), passed to a label in metrics.Label.Record"}},
	{"embedded receiver of a value given away", "type server struct{ metrics.Label }\nvar s server", `s.Label = metrics.Label(r.Host)
	metrics.Each@(server.Record)`, []string{"Host (r.Host), passed to a label in metrics.Label.Record"}},
	{"one of two methods", "var m metrics.M", `f := m.Observe
	if len(r.Method) > 4 {
		f = m.Count
	}
	f@(r.Host)`, []string{
		"Host (r.Host), passed to a label in metrics.M.Count",
		"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"one method of two receivers", "var m, n metrics.M", `f := m.Observe
	if len(r.Method) > 4 {
		f = n.Observe
	}
	f@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"interface method as a value", "var o metrics.Observer", `f := o.Observe
	f@(r.Host)`, []string{"Host (r.Host)"}},
	{"values of other calls", "var m metrics.M", `f := m.Observe
	f("fixed")
	g := m.Observe
	g@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"bounded", "var m metrics.M", `f := m.Observe
	if h := r.Host; h == "a" {
		f(h)
		metrics.Record(h)
	}`, nil},
}

// moreWrapperForms were written after the code they test.
var moreWrapperForms = []wrapperForm{
	{"several arguments", "", `metrics.Pair@(
		r.URL.Path,
		"fixed")`, []string{"URL path (r.URL.Path), passed to a label in metrics.Pair"}},
	{"in an if statement", "", `if f := requests.WithLabelValues; r.Method == "GET" {
		f@(r.Host).Inc()
	}`, []string{"Host (r.Host)"}},
	{"map of methods", "var m metrics.M\nvar table = map[string]func(string){\"a\": m.Observe}", `table["a"](r.Host)`, nil},
	{"curried vec", "", `with := requests.MustCurryWith(nil).WithLabelValues
	with@(r.Host, "x").Inc()`, []string{"Host (r.Host)"}},
	{"With as a value", "", `with := requests.With
	with@(prometheus.Labels{"label": r.Host}).Inc()`, []string{"Host (r.Host)"}},
	{"closure over a method value", "var m metrics.M", `f := m.Observe
	func() {
		f@(r.Host)
	}()`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"returned method value", "var m metrics.M\nfunc observer() func(string) { return m.Observe }", `observer()@(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"generic caller", "func wrap[T ~string](v T) {\n\tmetrics.Record@(v)\n}", `wrap(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.Record"}},
	{"generic method value of a generic caller", "func wrap[T ~string](v T) {\n\tvar c metrics.Counter[T]\n\tf := c.Observe\n\tf@(v)\n}", `wrap(r.Host)`, []string{"Host (r.Host), passed to a label in metrics.Counter.Observe"}},
	{"two receivers of one value", "", `f := metrics.Label(r.Host).@Record
	if len(r.Method) > 4 {
		f = metrics.Label(r.URL.Path).@Record
	}
	f()`, []string{"Host (r.Host), passed to a label in metrics.Label.Record", "URL path (r.URL.Path), passed to a label in metrics.Label.Record"}},
	{"deferred receiver", "", `@defer metrics.Label(r.Host).Record()`, []string{"Host (r.Host), passed to a label in metrics.Label.Record"}},
	{"constant receiver", "", `f := metrics.Label("fixed").Record
	f()
	metrics.Each(f)`, nil},
	{"value never called", "var m metrics.M", `metrics.Each(m.Observe)
	metrics.Each(r.Host)`, nil},
	{"shadowed type argument order", "", `metrics.Pair[metrics.Label, string]@(metrics.Label(r.Host), "x")`, []string{"Host (r.Host), passed to a label in metrics.Pair"}},
	{"method expression in a package-level value", "var observe = (*metrics.M).Observe\nvar m metrics.M", `observe@(&m, r.Host)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
	{"embedded receiver in a table", "type server struct{ metrics.Label }\nvar s server\nvar fns = []any{@server.Record}", `s.Label = metrics.Label(r.Host)
	metrics.Each(fns)`, []string{"Host (r.Host), passed to a label in metrics.Label.Record"}},
	{"recursion", "func loop(f func(string), s string, n int) {\n\tf@(s)\n\tloop(f, s, n-1)\n}\nvar m metrics.M", `loop(m.Observe, r.Host, 3)`, []string{"Host (r.Host), passed to a label in metrics.M.Observe"}},
}

func (f wrapperForm) source(ignore bool) string {
	src := `package p

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"

	"metrics"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "r"}, []string{"label"})

var _ metrics.M

` + f.decls + `

func handle(w http.ResponseWriter, r *http.Request) {
	` + f.body + `
}
`
	if !ignore {
		return src
	}
	var lines []string
	for _, l := range strings.Split(src, "\n") {
		if strings.Contains(l, "@") {
			lines = append(lines, "//cardinalint:ignore bounded by the proxy")
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "\n")
}

func TestWrapperPositions(t *testing.T) { testWrapperForms(t, wrapperForms) }

func TestMoreWrapperPositions(t *testing.T) { testWrapperForms(t, moreWrapperForms) }

func testWrapperForms(t *testing.T, forms []wrapperForm) {
	t.Helper()
	files := map[string]string{"metrics/metrics.go": positionMetrics}
	for name, src := range stubs(t) {
		if strings.HasPrefix(name, "github.com/prometheus/") {
			files[name] = src
		}
	}
	var pkgs []string
	for i, f := range forms {
		pkg, ignored := fmt.Sprintf("p%d", i), fmt.Sprintf("ignored%d", i)
		pkgs = append(pkgs, pkg, ignored)
		files[pkg+"/p.go"] = strings.ReplaceAll(f.source(false), "@", "")
		files[ignored+"/p.go"] = strings.ReplaceAll(f.source(true), "@", "")
	}
	dir, cleanup, err := analysistest.WriteFiles(files)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	a, err := cardinalint.New([]string{"metrics.Observer.Observe:0"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, res := range analysistest.Run(ignoreErrors{}, dir, a, pkgs...) {
		pkg := res.Action.Package
		got[pkg.PkgPath] = []string{}
		for _, d := range res.Diagnostics {
			p := pkg.Fset.Position(d.Pos)
			got[pkg.PkgPath] = append(got[pkg.PkgPath], fmt.Sprintf("%s:%d:%d: %s", filepath.Base(p.Filename), p.Line, p.Column, d.Message))
		}
	}
	for i, f := range forms {
		t.Run(f.name, func(t *testing.T) {
			plain, ignored := got[pkgs[2*i]], got[pkgs[2*i+1]]
			if plain == nil || ignored == nil {
				t.Fatal("not analyzed")
			}
			want := f.wants()
			slices.Sort(plain)
			slices.Sort(want)
			if !slices.Equal(plain, want) {
				t.Errorf("reported\n%s\nwant\n%s", strings.Join(plain, "\n"), strings.Join(want, "\n"))
			}
			if len(ignored) > 0 {
				t.Errorf("reported despite ignore comments\n%s", strings.Join(ignored, "\n"))
			}
		})
	}
}

// wants returns the expected reports of f.
func (f wrapperForm) wants() []string {
	var at []string
	for i, l := range strings.Split(f.source(false), "\n") {
		if col := strings.Index(l, "@"); col >= 0 {
			at = append(at, fmt.Sprintf("p.go:%d:%d", i+1, col+1))
		}
	}
	var out []string
	for i, m := range f.messages {
		out = append(out, at[min(i, len(at)-1)]+": unbounded metric label: value comes from request "+m)
	}
	return out
}
