// Package spans covers OpenTelemetry span attributes, which are per-event
// data, not metric labels: raw request data on spans is not reported.
package spans

import (
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

var (
	tracer   trace.Tracer
	requests metric.Int64Counter
)

func setAttributes(w http.ResponseWriter, r *http.Request) {
	span := trace.SpanFromContext(r.Context())
	span.SetAttributes(attribute.String("url.path", r.URL.Path), attribute.String("server.address", r.Host))
}

func startOptions(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "handle", trace.WithAttributes(attribute.String("url.full", r.URL.String())))
	defer span.End()
	_ = ctx
}

func event(w http.ResponseWriter, r *http.Request) {
	span := trace.SpanFromContext(r.Context())
	span.AddEvent("request", trace.WithAttributes(attribute.String("url.path", r.URL.Path)))
}

// The same attribute slice goes to a span (quiet) and to a metric (flag).
func shared(w http.ResponseWriter, r *http.Request) {
	attrs := []attribute.KeyValue{attribute.String("url.path", r.URL.Path)}
	span := trace.SpanFromContext(r.Context())
	span.SetAttributes(attrs...)
	requests.Add(r.Context(), 1, metric.WithAttributes(attrs...)) // want `value comes from request URL path \(r\.URL\.Path\)$`
}
