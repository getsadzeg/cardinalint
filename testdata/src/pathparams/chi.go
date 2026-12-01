package pathparams

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// chi v5: chi.URLParam(r, key).
func chiURLParam(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		requests.WithLabelValues(chi.URLParam(r, "userID")).Inc() // want `value comes from path parameter \(chi\.URLParam\(r, "userID"\)\)$`
	})
}

func chiURLParamPresent(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(strconv.FormatBool(chi.URLParam(r, "userID") != "")).Inc()
}
