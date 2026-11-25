// Package tracking_slices covers flow through slices: literals, indexed
// writes, append, copy, and variadic helpers.
package tracking_slices

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"code", "method", "host", "url"})

func literal(w http.ResponseWriter, r *http.Request) {
	lvs := []string{"200", r.Method, r.Host, "/"}
	requests.WithLabelValues(lvs...).Inc() // want "unbounded metric label"
}

func indexedWrite(w http.ResponseWriter, r *http.Request) {
	values := make([]string, 4)
	values[0] = "200"
	values[1] = r.Method
	values[2] = "localhost"
	values[3] = r.URL.Path
	requests.WithLabelValues(values...).Inc() // want "unbounded metric label"
}

func appended(w http.ResponseWriter, r *http.Request) {
	lvs := []string{"200", r.Method}
	lvs = append(lvs, r.Host, "/")
	requests.WithLabelValues(lvs...).Inc() // want "unbounded metric label"
}

func copied(w http.ResponseWriter, r *http.Request) {
	src := []string{"200", r.Method, "localhost", r.URL.Path}
	dst := make([]string, len(src))
	copy(dst, src)
	requests.WithLabelValues(dst...).Inc() // want "unbounded metric label"
}

func element(w http.ResponseWriter, r *http.Request) {
	parts := []string{r.URL.Path, r.Host}
	requests.WithLabelValues("200", "GET", "localhost", parts[1]).Inc() // want "unbounded metric label"
}

// Variadic helper holding the sink.
func observe(lvs ...string) {
	requests.WithLabelValues(lvs...).Inc() // want "unbounded metric label"
}

func viaVariadic(w http.ResponseWriter, r *http.Request) {
	observe("200", r.Method, r.Host, "/")
}

func viaVariadicSpread(w http.ResponseWriter, r *http.Request) {
	lvs := []string{"200", r.Method, "localhost", r.URL.Path}
	observe(lvs...)
}

func observeBounded(lvs ...string) {
	requests.WithLabelValues(lvs...).Inc()
}

func constantSlices(w http.ResponseWriter, r *http.Request) {
	lvs := []string{"200", r.Method}
	lvs = append(lvs, "localhost", r.Pattern)
	requests.WithLabelValues(lvs...).Inc()
	observeBounded("200", r.Method, "localhost", "/")
}
