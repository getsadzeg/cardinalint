// Package tracking_funcs covers calls through func values: every function
// the package puts into the value may be called.
package tracking_funcs

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, []string{"label"})

type labelFunc func(r *http.Request) string

func rawPath(r *http.Request) string { return r.URL.Path }
func host(r *http.Request) string    { return r.Host }
func pattern(r *http.Request) string { return r.Pattern }

func chosen(raw bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f := pattern
		if raw {
			f = rawPath
		}
		requests.WithLabelValues(f(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

func converted(w http.ResponseWriter, r *http.Request) {
	f := labelFunc(rawPath)
	requests.WithLabelValues(f(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func fromInterface(w http.ResponseWriter, r *http.Request) {
	var v any = host
	f := v.(func(*http.Request) string)
	requests.WithLabelValues(f(r)).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func pick() func(*http.Request) string { return host }

func returned(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(pick()(r)).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func pickTwo() (safe, raw func(*http.Request) string) { return pattern, rawPath }

func returnedPair(w http.ResponseWriter, r *http.Request) {
	safe, raw := pickTwo()
	requests.WithLabelValues(safe(r)).Inc()
	requests.WithLabelValues(raw(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func apply(f func(*http.Request) string, r *http.Request) string { return f(r) }

func passed(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(apply(host, r)).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func capturedFunc(w http.ResponseWriter, r *http.Request) {
	f := rawPath
	go func() {
		requests.WithLabelValues(f(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}()
}

// Reassigned, so the closure holds the variable and not its value.
func capturedVariable(raw bool) http.HandlerFunc {
	f := pattern
	if raw {
		f = host
	}
	return func(w http.ResponseWriter, r *http.Request) {
		requests.WithLabelValues(f(r)).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

var global = pattern

func useRaw() { global = rawPath }

func fromGlobal(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(global(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

type options struct{ label labelFunc }

func defaults() options { return options{label: rawPath} }

func fromResultField(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(defaults().label(r)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

type namer struct{ prefix string }

func (n *namer) name(r *http.Request) string { return n.prefix + r.Host }

func methodValue(w http.ResponseWriter, r *http.Request) {
	f := (&namer{prefix: "host:"}).name
	requests.WithLabelValues(f(r)).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func methodExpression(w http.ResponseWriter, r *http.Request) {
	f := (*namer).name
	requests.WithLabelValues(f(&namer{}, r)).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// A func called by a goroutine and by defer, each with an argument.
func observe(label string) {
	requests.WithLabelValues(label).Inc() // want `value comes from request URL path \(r\.URL\.Path\), request Host \(r\.Host\)$`
}

func goAndDefer(w http.ResponseWriter, r *http.Request) {
	f := observe
	go f(r.URL.Path)
	defer f(r.Host)
}

func safeOnly(w http.ResponseWriter, r *http.Request) {
	f := pattern
	requests.WithLabelValues(f(r)).Inc()
}

// A method on a func type, as a method value.
func (f labelFunc) call(r *http.Request) string { return f(r) }

func methodOfFunc(w http.ResponseWriter, r *http.Request) {
	g := labelFunc(host).call
	requests.WithLabelValues(g(r)).Inc() // want `value comes from request Host \(r\.Host\)$`
}
