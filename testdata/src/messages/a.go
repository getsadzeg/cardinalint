// Package messages covers the text of warnings: every distinct value is
// named once, in the order of its source, on one line.
package messages

import (
	"net/http"

	"crosspkg/metrics"
	"crosspkg/reqinfo"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	one   = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "one"}, []string{"a"})
	two   = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "two"}, []string{"a", "b"})
	three = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "three"}, []string{"a", "b", "c"})
)

// The label order differs from the order of the sources.
func inSourceOrder(w http.ResponseWriter, r *http.Request) {
	path, host, agent := r.URL.Path, r.Host, r.UserAgent()
	three.WithLabelValues(agent, host, path).Inc() // want `value comes from request URL path \(r\.URL\.Path\), request Host \(r\.Host\), request header \(r\.UserAgent\(\)\)$`
}

// The same expression read in two places is one entry.
func readTwice(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if r.Method == "GET" {
		path = r.URL.Path
	}
	one.WithLabelValues(path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// Different expressions for the same data are not merged.
func sameKind(w http.ResponseWriter, r *http.Request) {
	two.WithLabelValues(r.URL.Path, r.URL.RawPath).Inc() // want `value comes from request URL path \(r\.URL\.Path\), request URL path \(r\.URL\.RawPath\)$`
}

func observe(label string) {
	one.WithLabelValues(label).Inc() // want `value comes from request Host \(r\.Host\), request URL path \(req\.URL\.Path\), request header \(r\.Referer\(\)\)$`
}

func first(w http.ResponseWriter, r *http.Request)    { observe(r.Host) }
func second(w http.ResponseWriter, req *http.Request) { observe(req.URL.Path) }

// The same value through two helpers is two entries: each names its helper.
func twoHelpers(w http.ResponseWriter, r *http.Request) {
	two.WithLabelValues(reqinfo.Tenant(r), reqinfo.TenantOrDefault(r)).Inc() // want `value comes from request header \(r\.Header\.Get\("X-Tenant"\)\) via reqinfo\.Tenant, request header \(r\.Header\.Get\("X-Tenant"\)\) via reqinfo\.TenantOrDefault$`
}

func sinkHelper(w http.ResponseWriter, r *http.Request) {
	metrics.Observe(r.Host + r.URL.Path) // want `value comes from request Host \(r\.Host\), request URL path \(r\.URL\.Path\), passed to a label in metrics\.Observe$`
}

func multiLineCall(w http.ResponseWriter, r *http.Request) {
	// want +1 `^unbounded metric label: value comes from request header \(r\.Header\.Get\(.X- Odd.\)\)$`
	one.WithLabelValues(r.Header.Get(`X-
Odd`)).Inc()
}

// Every value is named, however many there are.
func many(w http.ResponseWriter, r *http.Request) {
	all := r.URL.Path + r.URL.RawPath + r.URL.Host + r.Host + r.RequestURI + r.RemoteAddr + r.UserAgent() + r.Referer()
	one.WithLabelValues(all).Inc() // want `value comes from request URL path \(r\.URL\.Path\), request URL path \(r\.URL\.RawPath\), request URL host \(r\.URL\.Host\), request Host \(r\.Host\), request URI \(r\.RequestURI\), client address \(r\.RemoteAddr\), request header \(r\.UserAgent\(\)\), request header \(r\.Referer\(\)\)$`
}
