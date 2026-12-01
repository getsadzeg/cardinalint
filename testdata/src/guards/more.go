package guards

import (
	"net/http"
	"strings"
)

// != a constant skips the iteration; what remains is that constant.
func rangeContinue(w http.ResponseWriter, r *http.Request) {
	for _, p := range strings.Split(r.URL.Path, "/") {
		if p != "api" {
			continue
		}
		requests.WithLabelValues(p).Inc()
	}
}

// Allowlist keyed by method and path: membership bounds the path.
var knownRoutes = map[string]bool{
	"GET /api/users":   true,
	"POST /api/orders": true,
}

func allowlistCompositeKey(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if !knownRoutes[r.Method+" "+p] {
		return
	}
	requests.WithLabelValues(p).Inc()
}

// A length check does not limit the value to known constants.
func lengthCheck(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if len(p) == 3 {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}
