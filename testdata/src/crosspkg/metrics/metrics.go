// Package metrics holds sink-side helpers that crosspkg/caller calls across
// the package boundary: concrete functions and methods whose parameter
// reaches WithLabelValues. Nothing in this package passes them an unbounded
// value, so none of its own sink calls is reported; the finding is reported
// at the call into the helper in the calling package.
package metrics

import "github.com/prometheus/client_golang/prometheus"

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, []string{"label"})

// Observe passes its parameter to a sink.
func Observe(label string) {
	requests.WithLabelValues(label).Inc()
}

// ObserveVia reaches the sink through an in-package call.
func ObserveVia(label string) {
	Observe(label)
}

// ObserveStatus passes only its first parameter to a sink.
func ObserveStatus(route string, code int) {
	if code >= 500 {
		requests.WithLabelValues(route).Inc()
	}
}

// Recorder is a concrete type whose method passes its parameter to a sink.
type Recorder struct{ vec *prometheus.CounterVec }

func NewRecorder() *Recorder { return &Recorder{vec: requests} }

func (rec *Recorder) Record(label string) {
	rec.vec.WithLabelValues(label).Inc()
}

// Sink is an interface; calls through it are sinks only with -sinks.
type Sink interface {
	Record(label string)
}

func NewSink() Sink { return NewRecorder() }

// Startup calls the helpers with constants.
func Startup() {
	Observe("startup")
	NewRecorder().Record("startup")
}
