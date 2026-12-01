// Package gorilla covers gorilla/mux: mux.CurrentRoute(r).GetPathTemplate()
// is a route template; the raw path is still raw.
package gorilla

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"route"})

func templateMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		route, _ := mux.CurrentRoute(r).GetPathTemplate()
		requests.WithLabelValues(route).Inc()
	})
}

func rawMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	})
}

var (
	_ mux.MiddlewareFunc = templateMiddleware
	_ mux.MiddlewareFunc = rawMiddleware
)
