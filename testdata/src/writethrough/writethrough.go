// Package writethrough covers functions of the package that write into the
// slice or map a parameter points to: the caller's argument holds what was
// written once the call returns.
package writethrough

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"path"})

func fill(dst []string, s string) { dst[0] = s }

func fillSlice(w http.ResponseWriter, r *http.Request) {
	dst := make([]string, 1)
	fill(dst, r.URL.Path)
	requests.WithLabelValues(dst...).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func fillSliceConstant(w http.ResponseWriter, r *http.Request) {
	dst := make([]string, 1)
	fill(dst, "/fixed")
	requests.WithLabelValues(dst...).Inc()
}

type labelMap map[string]string

// set writes into its receiver, like gmetric.AttributeMap.Sets.
func (m labelMap) set(k, v string) { m[k] = v }

func fillMap(w http.ResponseWriter, r *http.Request) {
	m := labelMap{}
	m.set("path", r.URL.Path)
	requests.With(prometheus.Labels(m)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}
