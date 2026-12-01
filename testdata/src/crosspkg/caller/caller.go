// Package caller covers flow across package boundaries through concrete
// functions and methods (crosspkg/reqinfo on the source side, crosspkg/metrics
// on the sink side). A helper in another package that returns a source
// value is a source; a helper whose parameter reaches a sink is a sink, and
// the finding is reported here, at the call into it (once per call, as for a
// -sinks wrapper), not at the helper's own sink. Calls through interfaces
// are not followed on the source side, and are sinks only with -sinks.
package caller

import (
	"net/http"

	"crosspkg/metrics"
	"crosspkg/reqinfo"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

// ---- source side ----

func sourceHelper(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(reqinfo.Tenant(r)).Inc() // want `value comes from request header \(r\.Header\.Get\("X-Tenant"\)\) via reqinfo\.Tenant$`
}

func sourceHelperChain(w http.ResponseWriter, r *http.Request) {
	tenant := reqinfo.TenantOrDefault(r)
	requests.WithLabelValues(tenant).Inc() // want `value comes from request header \(r\.Header\.Get\("X-Tenant"\)\) via reqinfo\.TenantOrDefault$`
}

func sourceMultiResult(w http.ResponseWriter, r *http.Request) {
	team, err := reqinfo.Team(r)
	if err != nil {
		return
	}
	requests.WithLabelValues(team).Inc() // want `value comes from request header \(r\.Header\.Values\("X-Team"\)\) via reqinfo\.Team$`
}

func sourceMethod(w http.ResponseWriter, r *http.Request) {
	e := &reqinfo.Extractor{Header: "X-Client"}
	requests.WithLabelValues(e.Value(r)).Inc() // want `value comes from request header \(r\.Header\.Get\(e\.Header\)\) via reqinfo\.Extractor\.Value$`
}

func constantHelper(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(reqinfo.Region(r)).Inc()
}

func normalizedHelper(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(reqinfo.Kind(r)).Inc()
}

func sourceInterface(w http.ResponseWriter, r *http.Request) {
	s := reqinfo.NewSource("X-Client")
	requests.WithLabelValues(s.Value(r)).Inc()
}

// ---- sink side ----

func sinkHelper(w http.ResponseWriter, r *http.Request) {
	metrics.Observe(r.URL.Path) // want `value comes from request URL path \(r\.URL\.Path\), passed to a label in metrics\.Observe$`
}

func sinkHelperChain(w http.ResponseWriter, r *http.Request) {
	metrics.ObserveVia(r.URL.Path) // want `value comes from request URL path \(r\.URL\.Path\), passed to a label in metrics\.ObserveVia$`
}

func sinkHelperParam(w http.ResponseWriter, r *http.Request) {
	metrics.ObserveStatus(r.URL.Path, 500) // want `value comes from request URL path \(r\.URL\.Path\), passed to a label in metrics\.ObserveStatus$`
	metrics.ObserveStatus(r.Pattern, len(r.URL.Path))
}

func sinkMethod(w http.ResponseWriter, r *http.Request) {
	metrics.NewRecorder().Record(r.Host) // want `value comes from request Host \(r\.Host\), passed to a label in metrics\.Recorder\.Record$`
}

func sinkHelperBounded(w http.ResponseWriter, r *http.Request) {
	metrics.Observe(r.Pattern)
	metrics.Observe(r.Method)
}

func sinkInterface(w http.ResponseWriter, r *http.Request) {
	metrics.NewSink().Record(r.URL.Path)
}

// ---- both sides ----

func bothSides(w http.ResponseWriter, r *http.Request) {
	metrics.Observe(reqinfo.Tenant(r)) // want `value comes from request header \(r\.Header\.Get\("X-Tenant"\)\) via reqinfo\.Tenant, passed to a label in metrics\.Observe$`
}

// A call into a cross-package sink helper inside a same-package helper is
// that helper's sink call, reported once there.
func observeLocal(label string) {
	metrics.Observe(label) // want `value comes from request URL path \(r\.URL\.Path\), request header \(r\.Header\.Get\("X-Tenant"\)\), passed to a label in metrics\.Observe$`
}

func viaLocalHelper(w http.ResponseWriter, r *http.Request) {
	observeLocal(r.URL.Path)
	observeLocal(r.Header.Get("X-Tenant"))
}
