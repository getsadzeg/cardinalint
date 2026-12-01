// Package suppression covers //cardinalint:ignore <reason>. It suppresses
// the reports in the statement it is in, or else in the one that starts right
// below it. Without a reason it does not suppress, and the directive itself is
// reported.
package suppression

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"path"})

func lineAbove(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore internal admin server, paths are fixed by the proxy
	requests.WithLabelValues(r.URL.Path).Inc()
}

func sameLine(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.Host).Inc() //cardinalint:ignore single-tenant, Host is pinned by the load balancer
}

func noReasonAbove(w http.ResponseWriter, r *http.Request) {
	// want +1 "cardinalint:ignore needs a reason"
	//cardinalint:ignore
	requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func noReasonSameLine(w http.ResponseWriter, r *http.Request) {
	// want +1 `value comes from request Host \(r\.Host\)$` "cardinalint:ignore needs a reason"
	requests.WithLabelValues(r.Host).Inc() //cardinalint:ignore
}

// A directive two lines above does not apply.
func tooFarAbove(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore this comment is not adjacent to the sink

	requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// A directive on one sink does not cover the next one.
func onlyOneSink(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore first label is reviewed
	requests.WithLabelValues(r.URL.Path).Inc()
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}
