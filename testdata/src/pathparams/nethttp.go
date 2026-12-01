package pathparams

import (
	"net/http"
	"strconv"
)

// net/http (Go 1.22+): r.PathValue.
func pathValue(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.PathValue("id")).Inc() // want `value comes from path parameter \(r\.PathValue\("id"\)\)$`
}

func pathValueMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		requests.WithLabelValues(r.Pattern).Inc()
		requests.WithLabelValues(r.PathValue("tenant")).Inc() // want `value comes from path parameter \(r\.PathValue\("tenant"\)\)$`
	})
}

func pathValuePresent(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(strconv.FormatBool(r.PathValue("id") != "")).Inc()
}
