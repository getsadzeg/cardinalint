// Package tracking_closures covers flow through closures and func values:
// captured variables, deferred closures, local func values, and a
// func-typed struct field whose default returns the raw path.
package tracking_closures

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

func captured(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	record := func() {
		requests.WithLabelValues(p).Inc() // want "unbounded metric label"
	}
	record()
}

func deferred(w http.ResponseWriter, r *http.Request) {
	host := r.Host
	defer func() {
		requests.WithLabelValues(host).Inc() // want "unbounded metric label"
	}()
}

func deferredArgs(w http.ResponseWriter, r *http.Request) {
	defer func(req *http.Request) {
		requests.WithLabelValues(req.URL.Path).Inc() // want "unbounded metric label"
	}(r)
}

func funcValue(w http.ResponseWriter, r *http.Request) {
	labelOf := func(req *http.Request) string { return req.URL.Path }
	requests.WithLabelValues(labelOf(r)).Inc() // want "unbounded metric label"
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
		requests.WithLabelValues(m.URLLabel(r)).Inc() // want "unbounded metric label"
	})
}

// Method value.
type pathLabeler struct{}

func (pathLabeler) label(r *http.Request) string { return r.URL.Path }

func methodValue(w http.ResponseWriter, r *http.Request) {
	f := pathLabeler{}.label
	requests.WithLabelValues(f(r)).Inc() // want "unbounded metric label"
}
