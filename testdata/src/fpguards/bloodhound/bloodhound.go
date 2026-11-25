// Package bloodhound is a minimized rewrite of BloodHound's handler label:
// the gorilla/mux route template for matched, opted-in routes, and constants
// otherwise. Must not be reported.
//
// normalizer: https://github.com/SpecterOps/BloodHound/blob/9045c573f770909ad32e17b3aff114484d09e327/cmd/api/src/api/middleware/middleware.go#L363
// sink:       https://github.com/SpecterOps/BloodHound/blob/9045c573f770909ad32e17b3aff114484d09e327/cmd/api/src/api/middleware/middleware.go#L395
package bloodhound

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
)

const unmatchedRouteLabel = "unmatched"

var apiRequests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "api_requests_total"}, []string{"handler", "code"})

type metricsHandler interface{ detailedMetrics() }

func routeTemplateFor(router *mux.Router, r *http.Request) (string, bool) {
	var match mux.RouteMatch
	if !router.Match(r, &match) || match.Route == nil {
		return unmatchedRouteLabel, false
	} else if template, err := match.Route.GetPathTemplate(); err != nil {
		return unmatchedRouteLabel, false
	} else {
		_, marked := match.Route.GetHandler().(metricsHandler)
		return template, marked
	}
}

func normalizeHandlerLabel(template string, marked bool) string {
	if template == unmatchedRouteLabel {
		return unmatchedRouteLabel
	} else if marked {
		return template
	}
	return "other"
}

func MetricsMiddleware(router *mux.Router) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handlerLabels := prometheus.Labels{"handler": normalizeHandlerLabel(routeTemplateFor(router, r))}
			if curried, err := apiRequests.CurryWith(handlerLabels); err == nil {
				next.ServeHTTP(w, r)
				curried.WithLabelValues("200").Inc()
			}
		})
	}
}
