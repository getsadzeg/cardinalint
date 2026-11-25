// Package pathparams covers URL path parameters of incoming requests: their
// values come from the requested path, so they are unbounded. Parameter
// names come from the route template and are bounded. fasthttp's
// ctx.UserValue is not a source: applications store their own values there.
package pathparams

import "github.com/prometheus/client_golang/prometheus"

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})
