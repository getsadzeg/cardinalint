// Package otel covers OpenTelemetry metric sinks: metric.WithAttributes and
// metric.WithAttributeSet passed to instrument Add/Record.
package otel

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type instruments struct {
	requests metric.Int64Counter
	bytes    metric.Float64Counter
	duration metric.Float64Histogram
	sizes    metric.Int64Histogram
	inflight metric.Int64UpDownCounter
}

var inst instruments

func withAttributes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	inst.requests.Add(ctx, 1, metric.WithAttributes(attribute.String("url.path", r.URL.Path)))       // want `value comes from request URL path \(r\.URL\.Path\)$`
	inst.bytes.Add(ctx, 1, metric.WithAttributes(attribute.String("server.address", r.Host)))        // want `value comes from request Host \(r\.Host\)$`
	inst.duration.Record(ctx, 0.1, metric.WithAttributes(attribute.String("url.path", r.URL.Path)))  // want `value comes from request URL path \(r\.URL\.Path\)$`
	inst.sizes.Record(ctx, 10, metric.WithAttributes(attribute.String("url.full", r.URL.String())))  // want `value comes from request URL \(r\.URL\.String\(\)\)$`
	inst.inflight.Add(ctx, 1, metric.WithAttributes(attribute.Key("server.address").String(r.Host))) // want `value comes from request Host \(r\.Host\)$`

	inst.requests.Add(ctx, 1, metric.WithAttributes(attribute.String("http.route", r.Pattern)))
	inst.requests.Add(ctx, 1, metric.WithAttributes(attribute.String("http.request.method", r.Method)))
	inst.duration.Record(ctx, 0.1, metric.WithAttributes(attribute.Int("status", 200), attribute.String("route", "/fixed")))
}

func withAttributeSet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	set := attribute.NewSet(attribute.String("url.path", r.URL.Path), attribute.Int("status", 200))
	inst.requests.Add(ctx, 1, metric.WithAttributeSet(set)) // want `value comes from request URL path \(r\.URL\.Path\)$`

	inst.duration.Record(ctx, 0.1, metric.WithAttributeSet(attribute.NewSet(attribute.String("server.address", r.Host)))) // want `value comes from request Host \(r\.Host\)$`

	fixed := attribute.NewSet(attribute.String("http.route", r.Pattern))
	inst.requests.Add(ctx, 1, metric.WithAttributeSet(fixed))
}

// Attributes collected in a slice and spread into WithAttributes.
func attributeSlice(w http.ResponseWriter, r *http.Request) {
	attrs := []attribute.KeyValue{attribute.String("http.request.method", r.Method)}
	attrs = append(attrs, attribute.String("url.path", r.URL.Path))
	inst.requests.Add(r.Context(), 1, metric.WithAttributes(attrs...)) // want `value comes from request URL path \(r\.URL\.Path\)$`

	ok := []attribute.KeyValue{attribute.String("http.request.method", r.Method)}
	ok = append(ok, attribute.String("http.route", r.Pattern))
	inst.requests.Add(r.Context(), 1, metric.WithAttributes(ok...))
}

// Instrument passed as a parameter (still an OTel instrument interface).
func record(ctx context.Context, h metric.Float64Histogram, r *http.Request) {
	h.Record(ctx, 1, metric.WithAttributes(attribute.String("url.path", r.URL.Path))) // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func recordHandler(w http.ResponseWriter, r *http.Request) {
	record(r.Context(), inst.duration, r)
}
