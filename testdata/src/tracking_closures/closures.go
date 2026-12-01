// Package tracking_closures covers flow through closures and func values:
// captured variables, deferred closures, local func values, method values,
// and funcs stored in struct fields. A func stored in a field at setup and
// called later per request may be any func assigned to that field in this
// package (composite literals, assignments, package-level vars, functional
// options); funcs assigned outside the package are unknown and not reported.
package tracking_closures

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

func captured(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	record := func() {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
	record()
}

func deferred(w http.ResponseWriter, r *http.Request) {
	host := r.Host
	defer func() {
		requests.WithLabelValues(host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}()
}

func deferredArgs(w http.ResponseWriter, r *http.Request) {
	defer func(req *http.Request) {
		requests.WithLabelValues(req.URL.Path).Inc() // want `value comes from request URL path \(req\.URL\.Path\)$`
	}(r)
}

func funcValue(w http.ResponseWriter, r *http.Request) {
	labelOf := func(req *http.Request) string { return req.URL.Path }
	requests.WithLabelValues(labelOf(r)).Inc() // want `value comes from request URL path \(req\.URL\.Path\)$`
}

func funcValueBounded(w http.ResponseWriter, r *http.Request) {
	labelOf := func(req *http.Request) string { return req.Pattern }
	requests.WithLabelValues(labelOf(r)).Inc()
}

// Func-typed field with a default set in the constructor.
type LabelFunc func(r *http.Request) string

type Middleware struct {
	URLLabel   LabelFunc
	RouteLabel LabelFunc
}

func New() *Middleware {
	return &Middleware{
		URLLabel:   func(r *http.Request) string { return r.URL.Path },
		RouteLabel: func(r *http.Request) string { return r.Pattern },
	}
}

func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		requests.WithLabelValues(m.RouteLabel(r)).Inc()
		requests.WithLabelValues(m.URLLabel(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	})
}

// Method value.
type pathLabeler struct{}

func (pathLabeler) label(r *http.Request) string { return r.URL.Path }

func methodValue(w http.ResponseWriter, r *http.Request) {
	f := pathLabeler{}.label
	requests.WithLabelValues(f(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// Field set to a bounded default in the constructor and to a raw func by a
// setup method: both are origins.
type collector struct {
	labelFn LabelFunc
}

func newCollector() *collector {
	return &collector{labelFn: patternLabel}
}

func (c *collector) UseRawPaths() {
	c.labelFn = rawPathLabel
}

func (c *collector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(c.labelFn(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func patternLabel(r *http.Request) string { return r.Pattern }

func rawPathLabel(r *http.Request) string { return r.URL.Path }

// Every func assigned to the field is bounded.
type boundedCollector struct {
	labelFn LabelFunc
}

func newBoundedCollector(byMethod bool) *boundedCollector {
	b := &boundedCollector{labelFn: patternLabel}
	if byMethod {
		b.labelFn = func(r *http.Request) string { return r.Method }
	}
	return b
}

func (b *boundedCollector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(b.labelFn(r)).Inc()
}

// Field set in a package-level var.
type labeler struct {
	fn LabelFunc
}

var defaultLabeler = labeler{fn: rawPathLabel}

func globalLabeler(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(defaultLabeler.fn(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// Field set through a functional option; the option is used in this package
// with the raw func.
type options struct {
	label LabelFunc
}

type Option func(*options)

func WithLabel(f LabelFunc) Option {
	return func(o *options) { o.label = f }
}

func NewWithOptions(opts ...Option) http.Handler {
	o := &options{label: patternLabel}
	for _, opt := range opts {
		opt(o)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.WithLabelValues(o.label(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	})
}

func defaultHandler() http.Handler {
	return NewWithOptions(WithLabel(rawPathLabel))
}

// Exported field that only callers outside the package set: unknown origin.
type Hooks struct {
	Label LabelFunc
}

func (h *Hooks) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(h.Label(r)).Inc()
}
