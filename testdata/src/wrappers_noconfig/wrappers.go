// Package wrappers_noconfig is the same code as package wrappers, analyzed
// without -sinks: wrapper calls are not sinks unless declared.
package wrappers_noconfig

import (
	"context"
	"net/http"

	"gofr.dev/pkg/gofr/container"
)

func gofrHandler(m container.Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		m.RecordHistogram(ctx, "app_http_response", 0.1, "path", r.URL.Path, "method", r.Method)
		m.IncrementCounter(ctx, "app_requests", "host", r.Host)
	}
}

type recorder interface {
	Observe(ctx context.Context, labels ...string)
}

type server struct{ rec recorder }

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.rec.Observe(r.Context(), r.Host)
}

func emit(ctx context.Context, labels ...string) {}

func emitHandler(w http.ResponseWriter, r *http.Request) {
	emit(r.Context(), "path", r.URL.Path)
}
