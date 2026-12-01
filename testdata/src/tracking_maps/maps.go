// Package tracking_maps covers flow through maps: map literals, element
// writes, maps returned from helpers, and maps turned into ordered slices.
package tracking_maps

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"path", "method"})

func literalLookup(w http.ResponseWriter, r *http.Request) {
	m := map[string]string{"path": r.URL.Path}
	requests.WithLabelValues(m["path"], "GET").Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func elementWrite(w http.ResponseWriter, r *http.Request) {
	m := make(map[string]string)
	m["host"] = r.Host
	v, _ := m["host"]
	requests.WithLabelValues(v, "GET").Inc() // want `value comes from request Host \(r\.Host\)$`
}

func collect(r *http.Request) map[string]string {
	return map[string]string{"path": r.URL.Path, "method": r.Method}
}

// Map to slice in a fixed key order, then spread into the sink.
func ordered(keys []string, values map[string]string) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = values[k]
	}
	return out
}

func mapToSlice(w http.ResponseWriter, r *http.Request) {
	values := ordered([]string{"path", "method"}, collect(r))
	requests.WithLabelValues(values...).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func rangeOverMap(w http.ResponseWriter, r *http.Request) {
	var lvs []string
	for _, v := range collect(r) {
		lvs = append(lvs, v)
	}
	requests.WithLabelValues(lvs...).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func constantMap(w http.ResponseWriter, r *http.Request) {
	m := map[string]string{"path": "/fixed", "method": "GET"}
	m["method"] = r.Method
	requests.WithLabelValues(m["path"], m["method"]).Inc()
}

func constantLabels(w http.ResponseWriter, r *http.Request) {
	labels := prometheus.Labels{"path": "/fixed"}
	labels["method"] = r.Method
	requests.With(labels).Inc()
}
