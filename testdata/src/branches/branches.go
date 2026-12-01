// Package branches covers values merged from several branches: if any
// branch can carry raw request data to the sink, the sink is reported.
// A route template with a raw-path fallback is the common real-world form.
package branches

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"route"})

func emptyFallback(w http.ResponseWriter, r *http.Request) {
	route := r.Pattern
	if route == "" {
		route = r.URL.Path
	}
	requests.WithLabelValues(route).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func templateOrRaw(w http.ResponseWriter, r *http.Request) {
	var route string
	if cur := mux.CurrentRoute(r); cur != nil {
		route, _ = cur.GetPathTemplate()
	} else {
		route = r.URL.Path
	}
	requests.WithLabelValues(route).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func configFlag(skipRaw bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		route := chi.RouteContext(r.Context()).RoutePattern()
		if route == "" && !skipRaw {
			route = r.URL.Path
		}
		requests.WithLabelValues(route).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

func switchDefault(w http.ResponseWriter, r *http.Request) {
	var label string
	switch r.Method {
	case http.MethodGet:
		label = "read"
	case http.MethodPost:
		label = "write"
	default:
		label = r.URL.Path
	}
	requests.WithLabelValues(label).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func earlyReturnHelper(r *http.Request) string {
	if r.Pattern != "" {
		return r.Pattern
	}
	return r.Host
}

func viaHelper(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(earlyReturnHelper(r)).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// Every branch bounded.
func allBounded(w http.ResponseWriter, r *http.Request) {
	route := r.Pattern
	if route == "" {
		route = "unmatched"
	}
	requests.WithLabelValues(route).Inc()
}

func templateOrConstant(w http.ResponseWriter, r *http.Request) {
	route := "unmatched"
	if cur := mux.CurrentRoute(r); cur != nil {
		if tpl, err := cur.GetPathTemplate(); err == nil {
			route = tpl
		}
	}
	requests.WithLabelValues(route).Inc()
}

// The raw branch never reaches the sink.
func rawOnlyLogged(w http.ResponseWriter, r *http.Request) {
	route := r.Pattern
	if route == "" {
		raw := r.URL.Path
		_ = raw
		route = "unmatched"
	}
	requests.WithLabelValues(route).Inc()
}
