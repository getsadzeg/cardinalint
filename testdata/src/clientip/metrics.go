// Package clientip covers the client address of incoming requests: the
// remote address and the IP accessors that read it (or client-set
// forwarding headers) are unbounded. A bool derived from the address is not.
// The outgoing request's RemoteAddr is covered in package outgoing.
package clientip

import "github.com/prometheus/client_golang/prometheus"

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})
