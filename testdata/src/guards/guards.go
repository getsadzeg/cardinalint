// Package guards covers checks that bound a raw value before it reaches the
// sink: switch or == against constants, lookup in a package-level allowlist
// map literal that is never written, and a normalizer that returns only
// constants. Checks that do not bound the value itself (!= one constant,
// an allowlist map that is written, a normalizer that can return its input)
// do not count.
package guards

import (
	"net/http"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"path"})

// switch against constants, value used only inside the constant cases.
func switchConstants(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	label := "other"
	switch p {
	case "/healthz", "/readyz", "/metrics":
		label = p
	}
	requests.WithLabelValues(label).Inc()
}

// switch whose default keeps the raw value.
func switchDefaultRaw(w http.ResponseWriter, r *http.Request) {
	label := r.URL.Path
	switch label {
	case "/healthz":
		label = "health"
	}
	requests.WithLabelValues(label).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// == against constants.
func equalConstants(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if p == "/login" || p == "/logout" {
		requests.WithLabelValues(p).Inc()
		return
	}
	requests.WithLabelValues("other").Inc()
}

func notEqualReplaces(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if p != "/login" {
		p = "other"
	}
	requests.WithLabelValues(p).Inc()
}

// != one constant excludes a single value; everything else still passes.
func notEqualExcludesOne(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if p != "/graphql" {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// The sink is outside the guarded block.
func sinkOutsideGuard(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if p == "/login" {
		w.WriteHeader(http.StatusOK)
	}
	requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// Package-level allowlist map literal, never written.
var knownPaths = map[string]struct{}{
	"/api/users":  {},
	"/api/orders": {},
}

func allowlist(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if _, ok := knownPaths[p]; !ok {
		p = "other"
	}
	requests.WithLabelValues(p).Inc()
}

func allowlistEarlyReturn(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if _, ok := knownPaths[p]; !ok {
		return
	}
	requests.WithLabelValues(p).Inc()
}

var knownBoolPaths = map[string]bool{"/api/users": true}

func allowlistBool(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if knownBoolPaths[p] {
		requests.WithLabelValues(p).Inc()
	}
}

// A package-level map that is written at run time is not an allowlist.
var seenPaths = map[string]struct{}{"/": {}}

func remember(p string) { seenPaths[p] = struct{}{} }

func writtenMap(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	remember(p)
	if _, ok := seenPaths[p]; ok {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// Normalizer returning only constants.
func bucket(p string) string {
	switch {
	case strings.HasPrefix(p, "/api/"):
		return "api"
	case strings.HasPrefix(p, "/static/"):
		return "static"
	default:
		return "other"
	}
}

func normalizer(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(bucket(r.URL.Path)).Inc()
}

// Normalizer that can return its input.
func leakyBucket(p string) string {
	if strings.HasPrefix(p, "/api/") {
		return "api"
	}
	return p
}

func leakyNormalizer(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(leakyBucket(r.URL.Path)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}
