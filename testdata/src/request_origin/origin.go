// Package request_origin covers where a request comes from: an incoming
// request may reach the sink through variables, helpers, fields and
// interfaces, and so may one this program built, which is not a source.
package request_origin

import (
	"context"
	"net/http"
	"net/url"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, []string{"label"})

func build() *http.Request {
	req, _ := http.NewRequest(http.MethodGet, "https://api.example.com/", nil)
	return req
}

func buildWithError() (*http.Request, error) {
	return http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.example.com/", nil)
}

// ---- incoming ----

func either(proxy bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := build()
		if proxy {
			req = r
		}
		requests.WithLabelValues(req.URL.Path).Inc() // want `value comes from request URL path \(req\.URL\.Path\)$`
	}
}

func cloned(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.Clone(r.Context()).Host).Inc() // want `value comes from request Host \(r\.Clone\(r\.Context\(\)\)\.Host\)$`
}

func copied(w http.ResponseWriter, r *http.Request) {
	r2 := new(http.Request)
	*r2 = *r
	requests.WithLabelValues(r2.URL.Path).Inc() // want `value comes from request URL path \(r2\.URL\.Path\)$`
}

type call struct{ in, out *http.Request }

func inField(w http.ResponseWriter, r *http.Request) {
	c := &call{in: r, out: build()}
	requests.WithLabelValues(c.out.URL.Path).Inc()
	requests.WithLabelValues(c.in.URL.Path).Inc() // want `value comes from request URL path \(c\.in\.URL\.Path\)$`
}

func inResultField(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(callOf(r).out.Host).Inc()
	requests.WithLabelValues(callOf(r).in.Host).Inc() // want `value comes from request Host \(callOf\(r\)\.in\.Host\)$`
}

func callOf(r *http.Request) call { return call{in: r, out: build()} }

func urlVariable(w http.ResponseWriter, r *http.Request) {
	u := r.URL
	requests.WithLabelValues(u.Path).Inc() // want `value comes from request URL path \(u\.Path\)$`
}

func headerVariable(w http.ResponseWriter, r *http.Request) {
	h := r.Header
	requests.WithLabelValues(h.Get("X-Tenant")).Inc() // want `value comes from request header \(h\.Get\("X-Tenant"\)\)$`
}

// A helper called with an incoming and an outgoing request: the first one
// decides at its own call.
func pathOf(u *url.URL) string { return u.Path }

func helperURL(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(pathOf(build().URL)).Inc()
	requests.WithLabelValues(pathOf(r.URL)).Inc() // want `value comes from request URL path \(u\.Path\)$`
}

// The sink is in the helper: one incoming caller is enough.
func observe(req *http.Request) {
	requests.WithLabelValues(req.Host).Inc() // want `value comes from request Host \(req\.Host\)$`
}

func observeBoth(w http.ResponseWriter, r *http.Request) {
	observe(build())
	observe(r)
}

func inInterface(w http.ResponseWriter, r *http.Request) {
	var v any = r
	if req, ok := v.(*http.Request); ok {
		requests.WithLabelValues(req.URL.Path).Inc() // want `value comes from request URL path \(req\.URL\.Path\)$`
	}
}

func inClosure(w http.ResponseWriter, r *http.Request) {
	u := r.URL
	func() {
		requests.WithLabelValues(u.Path).Inc() // want `value comes from request URL path \(u\.Path\)$`
	}()
}

// Any of several handlers in the package may be the caller.
var current *url.URL

func setCurrent(w http.ResponseWriter, r *http.Request) { current = r.URL }

func reportCurrent() {
	requests.WithLabelValues(current.Path).Inc() // want `value comes from request URL path \(current\.Path\)$`
}

// Handlers that the package also calls with a request it built.

func Exported(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	defer func() {
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}()
}

func registered(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func setUp(mux *http.ServeMux, w http.ResponseWriter) {
	local := func(w http.ResponseWriter, r *http.Request) {
		requests.WithLabelValues(r.Host, w.Header().Get("X")).Inc() // want `value comes from request Host \(r\.Host\)$`
		setUp(mux, w)
	}
	mux.HandleFunc("/registered", registered)
	mux.HandleFunc("/local", local)
	Exported(w, build())
	registered(w, build())
	local(w, build())
}

// ---- outgoing ----

func outgoingHelper() {
	requests.WithLabelValues(build().URL.Path).Inc()
	req, err := buildWithError()
	if err == nil {
		requests.WithLabelValues(req.URL.Path).Inc()
	}
}

func literal() {
	req := &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "/fixed"}}
	requests.WithLabelValues(req.URL.Path, req.Host).Inc()
}

func outgoingClone() {
	req := build().Clone(context.Background())
	requests.WithLabelValues(req.Host).Inc()
	requests.WithLabelValues(build().WithContext(context.Background()).URL.Path).Inc()
}

// Only outgoing callers.
func observeOutgoing(req *http.Request) {
	requests.WithLabelValues(req.Host).Inc()
}

func callOutgoing() { observeOutgoing(build()) }

func outgoingEither(second bool) {
	req := build()
	if second {
		req, _ = buildWithError()
	}
	requests.WithLabelValues(req.Host).Inc()
}

func outgoingInInterface() {
	var v any = build()
	requests.WithLabelValues(v.(*http.Request).URL.Path).Inc()
}

func outgoingInClosure() {
	req := build()
	func() {
		requests.WithLabelValues(req.Host).Inc()
	}()
}

func outgoingReassigned() func() {
	var req *http.Request
	req = build()
	return func() {
		req = req.WithContext(context.Background())
		requests.WithLabelValues(req.Host).Inc()
	}
}

var template = build()

func outgoingPointers(second bool) {
	a, b := build(), build()
	p := &a
	if second {
		p = &b
	}
	requests.WithLabelValues((*p).Host).Inc()
}

func outgoingGlobal() {
	requests.WithLabelValues(template.Host, template.URL.Path).Inc()
}

func outgoingLoop() {
	req := build()
	for i := 0; i < 3; i++ {
		req = req.WithContext(context.Background())
	}
	requests.WithLabelValues(req.Host).Inc()
}

func outgoingPair() (int, *http.Request) { return 0, build() }

func outgoingSecond() {
	_, req := outgoingPair()
	requests.WithLabelValues(req.Host).Inc()
}
