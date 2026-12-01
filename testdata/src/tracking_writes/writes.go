// Package tracking_writes covers writes that reach the container a label is
// read from: through slices, conversions, interfaces, pointers, captured
// variables and parameters.
package tracking_writes

import (
	"net/http"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, []string{"label"})

func throughSlice(w http.ResponseWriter, r *http.Request) {
	lvs := make([]string, 2)
	copy(lvs[1:], []string{r.URL.Path})
	requests.WithLabelValues(lvs...).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

type labels map[string]string

func throughConversion(w http.ResponseWriter, r *http.Request) {
	m := map[string]string{}
	labels(m)["label"] = r.Host
	requests.With(m).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func throughPointer(w http.ResponseWriter, r *http.Request) {
	m := map[string]string{}
	p := &m
	(*p)["label"] = r.Host
	requests.With(m).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// Either map may be written.
func throughEither(first bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, b := prometheus.Labels{}, prometheus.Labels{}
		m := b
		if first {
			m = a
		}
		m["label"] = r.URL.Path
		requests.With(a).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
		requests.With(b).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// A helper that takes the map as an interface.
func put(v any, s string) { v.(prometheus.Labels)["label"] = s }

func throughInterface(w http.ResponseWriter, r *http.Request) {
	m := prometheus.Labels{}
	put(m, r.URL.Path)
	requests.With(m).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	fixed := prometheus.Labels{}
	put(fixed, "fixed")
	requests.With(fixed).Inc()
}

// Two calls deep, each a parameter.
func putTwice(m prometheus.Labels, s string) { put(m, s) }

func throughTwo(w http.ResponseWriter, r *http.Request) {
	m := prometheus.Labels{}
	putTwice(m, r.Host)
	requests.With(m).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// A helper that reads the request itself.
func putPath(m prometheus.Labels, r *http.Request) { m["label"] = r.URL.Path }

func helperReads(w http.ResponseWriter, r *http.Request) {
	m := prometheus.Labels{}
	putPath(m, r)
	requests.With(m).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// An out-parameter.
func assign(dst *string, s string) { *dst = s }

func outParameter(w http.ResponseWriter, r *http.Request) {
	var label string
	assign(&label, r.Host)
	requests.WithLabelValues(label).Inc() // want `value comes from request Host \(r\.Host\)$`
}

type holder struct{ m prometheus.Labels }

func newHolder() holder { return holder{m: prometheus.Labels{}} }

// A map held in a field of a call's result.
func throughField(w http.ResponseWriter, r *http.Request) {
	m := newHolder().m
	m["label"] = r.URL.Path
	requests.With(m).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// Closures that write variables of the enclosing function.
func captured(w http.ResponseWriter, r *http.Request) {
	label := "none"
	set := func() { label = r.URL.Path }
	set()
	requests.WithLabelValues(label).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func capturedTwice(w http.ResponseWriter, r *http.Request) {
	label := "none"
	func() {
		func() { label = r.Host }()
	}()
	requests.WithLabelValues(label).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func capturedMap(w http.ResponseWriter, r *http.Request) {
	m := prometheus.Labels{}
	set := func(s string) { m["label"] = s }
	set(r.URL.Path)
	requests.With(m).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func capturedField(w http.ResponseWriter, r *http.Request) {
	var h struct{ route, method string }
	set := func() { h.route, h.method = r.URL.Path, r.Method }
	set()
	requests.WithLabelValues(h.method).Inc()
	requests.WithLabelValues(h.route).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func capturedConstant(w http.ResponseWriter, r *http.Request) {
	label := "none"
	set := func() { label = r.Method }
	set()
	requests.WithLabelValues(label).Inc()
}

// Method values that write into their receiver.
func builderValue(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder
	write := b.WriteString
	write(r.URL.Path)
	requests.WithLabelValues(b.String()).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

type named struct{ b strings.Builder }

func builderField(w http.ResponseWriter, r *http.Request) {
	var n named
	write := n.b.WriteString
	write(r.Host)
	requests.WithLabelValues(n.b.String()).Inc() // want `value comes from request Host \(r\.Host\)$`
}

var shared strings.Builder

func builderGlobal(w http.ResponseWriter, r *http.Request) {
	write := shared.WriteString
	write(r.RequestURI)
	requests.WithLabelValues(shared.String()).Inc() // want `value comes from request URI \(r\.RequestURI\)$`
}
