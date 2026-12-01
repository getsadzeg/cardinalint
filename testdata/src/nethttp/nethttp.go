// Package nethttp covers net/http incoming-request sources.
// Raw sources: r.URL.Path, r.URL.String(), r.Host, r.URL.RawPath, r.RequestURI.
// Bounded: r.Pattern (Go 1.22+ ServeMux route pattern), r.Method.
package nethttp

import (
	"context"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

// Handler function shape.
func path(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func urlString(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.String()).Inc() // want `value comes from request URL \(r\.URL\.String\(\)\)$`
}

func host(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func rawPath(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.RawPath).Inc() // want `value comes from request URL path \(r\.URL\.RawPath\)$`
}

func requestURI(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.RequestURI).Inc() // want `value comes from request URI \(r\.RequestURI\)$`
}

func pattern(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.Pattern).Inc()
}

func method(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.Method).Inc()
}

func constant(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues("static").Inc()
}

// http.Handler implementation.
type handler struct{}

func (handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

type patternHandler struct{}

func (patternHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.Pattern).Inc()
}

// Middleware with an http.HandlerFunc literal.
func middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	})
}

func patternMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		requests.WithLabelValues(r.Pattern).Inc()
	})
}

// Handler registered on a ServeMux as a function literal.
func register(mux *http.ServeMux) {
	mux.HandleFunc("/items/{id}", func(w http.ResponseWriter, r *http.Request) {
		requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	})
	mux.HandleFunc("/orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		requests.WithLabelValues(r.Pattern).Inc()
	})
}

// A request derived from the incoming one is still incoming.
func derived(w http.ResponseWriter, r *http.Request) {
	r2 := r.WithContext(context.Background())
	requests.WithLabelValues(r2.URL.Path).Inc() // want `value comes from request URL path \(r2\.URL\.Path\)$`
}
