// Package testfiles has test files that must not be read: neither their own
// calls nor what they pass to the package's code.
package testfiles

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "x"}, []string{"path"})

// Only the test file passes request data.
func record(path string) {
	requests.WithLabelValues(path).Inc()
}

// Only the test file sets it, also in a package-level initializer.
var current string

func recordCurrent() {
	requests.WithLabelValues(current).Inc()
}

var label = func(r *http.Request) string { return "fixed" }

func recordLabel(r *http.Request) {
	requests.WithLabelValues(label(r)).Inc()
}

func handler(w http.ResponseWriter, r *http.Request) {
	record("/fixed")
	requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// A handler that only the test file calls still warns.
func testedHandler(r *http.Request) {
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}
