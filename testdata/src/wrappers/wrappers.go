// Package wrappers covers sinks declared with the -sinks flag. The test sets
//
//	-sinks=gofr.dev/pkg/gofr/container.Metrics.RecordHistogram:3,
//	       gofr.dev/pkg/gofr/container.Metrics.IncrementCounter:2,
//	       wrappers.recorder.Observe:1,
//	       wrappers.emit:1
//
// Arguments from the given index onward (variadic included) are label values.
// Arguments before the index are not label values.
package wrappers

import (
	"context"
	"net/http"

	"gofr.dev/pkg/gofr/container"
)

// Interface method in another package (import path contains dots).
func gofrHandler(m container.Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		m.RecordHistogram(ctx, "app_http_response", 0.1, "path", r.URL.Path, "method", r.Method) // want `value comes from request URL path \(r\.URL\.Path\)$`
		m.IncrementCounter(ctx, "app_requests", "host", r.Host)                                  // want `value comes from request Host \(r\.Host\)$`
		m.RecordHistogram(ctx, "app_http_response", 0.1, "path", r.Pattern, "method", r.Method)
		// Not a declared sink: SetGauge is absent from -sinks.
		m.SetGauge("app_last", 1, "path", r.URL.Path)
		// The metric name (index 1) comes before the label index.
		m.IncrementCounter(ctx, r.URL.Path, "method", r.Method)
	}
}

// Interface declared in this package.
type recorder interface {
	Observe(ctx context.Context, labels ...string)
}

type server struct{ rec recorder }

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.rec.Observe(r.Context(), r.Host) // want `value comes from request Host \(r\.Host\)$`
	s.rec.Observe(r.Context(), "fixed")
}

// Package-level function declared as a sink.
func emit(ctx context.Context, labels ...string) {}

func emitHandler(w http.ResponseWriter, r *http.Request) {
	lvs := []string{"path", r.URL.Path}
	emit(r.Context(), lvs...) // want `value comes from request URL path \(r\.URL\.Path\)$`
	emit(r.Context(), "path", r.Pattern)
}
