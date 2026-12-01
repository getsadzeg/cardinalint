// Package tracking_recursion covers functions that call themselves or each
// other: what they return and write is the same as without the recursion.
package tracking_recursion

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, []string{"label"})

// The second call's argument becomes the result of the first.
func last(n int, kept, s string) string {
	if n == 0 {
		return kept
	}
	return last(n-1, s, s)
}

func selfCall(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(last(3, "none", r.URL.Path)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func constantOnly(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(last(3, "none", "some")).Inc()
}

// Each parameter moves one place per call, through two functions.
func even(n int, a, b, c string) string {
	if n == 0 {
		return a
	}
	return odd(n-1, b, c, a)
}

func odd(n int, a, b, c string) string {
	if n == 0 {
		return a
	}
	return even(n-1, b, c, a)
}

func mutual(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(even(2, "x", "y", r.Host)).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// A recursive function that writes into its parameter.
func fill(n int, m prometheus.Labels, kept, s string) {
	if n == 0 {
		m["label"] = kept
		return
	}
	fill(n-1, m, s, s)
}

func writes(w http.ResponseWriter, r *http.Request) {
	m := prometheus.Labels{}
	fill(2, m, "none", r.URL.Path)
	requests.With(m).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// The sink is inside the recursion.
func observe(n int, label, next string) {
	requests.WithLabelValues(label).Inc() // want `value comes from request Host \(r\.Host\)$`
	if n > 0 {
		observe(n-1, next, next)
	}
}

func sinkInside(w http.ResponseWriter, r *http.Request) {
	observe(2, "none", r.Host)
}

// Three functions in a cycle.
func first(n int, a, b, c, d string) string {
	if n == 0 {
		return a
	}
	return second(n-1, b, c, d, a)
}

func second(n int, a, b, c, d string) string { return third(n, b, c, d, a) }
func third(n int, a, b, c, d string) string  { return first(n, b, c, d, a) }

func threeCycle(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(first(3, "a", "b", r.URL.Path, "d")).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	requests.WithLabelValues(first(3, "a", "b", "c", r.Host)).Inc()     // want `value comes from request Host \(r\.Host\)$`
	requests.WithLabelValues(first(3, "a", "b", "c", "d")).Inc()
}
