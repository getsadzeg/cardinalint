// Package tracking_calls covers flow through calls to functions and methods
// declared in the same package: arguments, return values, multiple results,
// and a sink inside a helper. A sink inside a helper is reported once, at
// the helper's sink call, however many callers pass unbounded values.
package tracking_calls

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

// Return value.
func pathOf(r *http.Request) string { return r.URL.Path }

func viaReturn(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(pathOf(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// Multiple results.
func hostAndMethod(r *http.Request) (string, string) { return r.Host, r.Method }

func viaMultiReturn(w http.ResponseWriter, r *http.Request) {
	host, method := hostAndMethod(r)
	requests.WithLabelValues(method).Inc()
	requests.WithLabelValues(host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// Argument to a helper that holds the sink.
func observe(label string) {
	requests.WithLabelValues(label).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func viaArgument(w http.ResponseWriter, r *http.Request) {
	observe(r.URL.Path)
}

func viaArgumentConstant(w http.ResponseWriter, r *http.Request) {
	observe("fixed")
}

// Two hops, through a method.
type recorder struct{ vec *prometheus.CounterVec }

func (rec *recorder) record(label string) {
	rec.vec.WithLabelValues(label).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func normalize(p string) string { return p }

func (rec *recorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec.record(normalize(r.Host))
}

// A helper only ever called with bounded values stays quiet.
func observeMethod(label string) {
	requests.WithLabelValues(label).Inc()
}

func boundedCaller(w http.ResponseWriter, r *http.Request) {
	observeMethod(r.Method)
	observeMethod(r.Pattern)
}

// Passing the whole request to a helper.
func recordRequest(r *http.Request) {
	requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func viaRequest(w http.ResponseWriter, r *http.Request) {
	recordRequest(r)
}

// Several helpers deep.
func outermost(label string) { outer(label) }
func outer(label string)     { middle("route:" + label) }
func middle(label string)    { inner(label) }
func inner(label string) {
	requests.WithLabelValues(label).Inc() // want `value comes from request URI \(r\.RequestURI\)$`
}

func viaFour(w http.ResponseWriter, r *http.Request) {
	outermost(r.RequestURI)
}
