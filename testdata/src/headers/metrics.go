// Package headers covers incoming request headers: every request header is
// set by the client, so its value is unbounded (User-Agent, Referer and
// custom headers alike). Response headers and the presence of a header are
// not sources; outgoing request headers are covered in package outgoing.
package headers

import "github.com/prometheus/client_golang/prometheus"

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})
