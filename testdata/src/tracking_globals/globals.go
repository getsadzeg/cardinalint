// Package tracking_globals covers package-level variables: what one function
// stores in a variable, another reads. A variable that only ever holds
// constants, route patterns or methods stays quiet.
package tracking_globals

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, []string{"label"})

var lastPath string

func remember(w http.ResponseWriter, r *http.Request) { lastPath = r.URL.Path }

func report() {
	requests.WithLabelValues(lastPath).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// Through a closure of another function.
var lastHost string

func rememberLater(w http.ResponseWriter, r *http.Request) {
	defer func() { lastHost = r.Host }()
}

func reportHost() {
	requests.WithLabelValues(lastHost).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// A field of a package-level struct.
var last struct{ agent, method string }

func rememberAgent(w http.ResponseWriter, r *http.Request) {
	last.agent = r.UserAgent()
	last.method = r.Method
}

func reportAgent() {
	requests.WithLabelValues(last.method).Inc()
	requests.WithLabelValues(last.agent).Inc() // want `value comes from request header \(r\.UserAgent\(\)\)$`
}

// An element of a package-level map.
var byKey = map[string]string{}

func rememberByKey(w http.ResponseWriter, r *http.Request) { byKey["uri"] = r.RequestURI }

func reportByKey() {
	requests.WithLabelValues(byKey["uri"]).Inc() // want `value comes from request URI \(r\.RequestURI\)$`
}

// Set when the package is initialized, from a func that reads the request.
var labelOf = func(r *http.Request) string { return r.URL.RawPath }

func viaInitialized(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(labelOf(r)).Inc() // want `value comes from request URL path \(r\.URL\.RawPath\)$`
}

var region = "eu"

func setRegion(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		region = "us"
	}
}

func reportRegion() {
	requests.WithLabelValues(region).Inc()
}
