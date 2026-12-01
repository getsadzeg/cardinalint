package nethttp

import "net/http"

func urlMethods(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.EscapedPath()).Inc() // want `value comes from request URL path \(r\.URL\.EscapedPath\(\)\)$`
	requests.WithLabelValues(r.URL.RequestURI()).Inc()  // want `value comes from request URI \(r\.URL\.RequestURI\(\)\)$`
	requests.WithLabelValues(r.URL.Hostname()).Inc()    // want `value comes from request URL host \(r\.URL\.Hostname\(\)\)$`
	requests.WithLabelValues(r.URL.Host).Inc()          // want `value comes from request URL host \(r\.URL\.Host\)$`
}

// Aliases of the request type.
type (
	request    = http.Request
	requestPtr = *http.Request
)

func aliases(w http.ResponseWriter, r *request) {
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func pointerAliases(w http.ResponseWriter, r requestPtr) {
	requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}
