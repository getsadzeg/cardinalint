package chi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// The routing context: parameter values and the remaining path come from the
// requested path; keys, patterns and the method do not.
func routeContext(w http.ResponseWriter, r *http.Request) {
	rctx := chi.RouteContext(r.Context())
	requests.WithLabelValues(rctx.URLParam("id")).Inc() // want `value comes from path parameter \(rctx\.URLParam\("id"\)\)$`
	requests.WithLabelValues(rctx.RoutePath).Inc()      // want `value comes from request URL path \(rctx\.RoutePath\)$`
	for i, key := range rctx.URLParams.Keys {
		requests.WithLabelValues(key).Inc()
		requests.WithLabelValues(rctx.URLParams.Values[i]).Inc() // want `value comes from path parameter \(rctx\.URLParams\.Values\)$`
	}
	requests.WithLabelValues(rctx.RoutePatterns[0]).Inc()
	requests.WithLabelValues(rctx.RouteMethod).Inc()
	requests.WithLabelValues(chi.URLParamFromCtx(r.Context(), "id")).Inc() // want `value comes from path parameter \(chi\.URLParamFromCtx\(r\.Context\(\), "id"\)\)$`
}
