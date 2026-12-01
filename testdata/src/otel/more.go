package otel

import (
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// The remaining instruments, and the observers of observable instruments.

type more struct {
	inflight metric.Float64UpDownCounter
	level    metric.Int64Gauge
	load     metric.Float64Gauge
}

func (m more) gauges(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	m.inflight.Add(ctx, 1, metric.WithAttributes(attribute.String("host", r.Host))) // want `value comes from request Host \(r\.Host\)$`
	m.level.Record(ctx, 1, metric.WithAttributes(attribute.String("host", r.Host))) // want `value comes from request Host \(r\.Host\)$`
	m.load.Record(ctx, 1, metric.WithAttributes(attribute.String("host", r.Host)))  // want `value comes from request Host \(r\.Host\)$`
	m.load.Record(ctx, 1, metric.WithAttributes(attribute.String("method", r.Method)))
}

// The label is in the second option.
func (m more) secondOption(w http.ResponseWriter, r *http.Request) {
	fixed := metric.WithAttributes(attribute.String("method", r.Method))
	m.level.Record(r.Context(), 1, fixed, metric.WithAttributes(attribute.String("host", r.Host))) // want `value comes from request Host \(r\.Host\)$`
}

var lastHost string

func rememberHost(w http.ResponseWriter, r *http.Request) { lastHost = r.Host }

func observe(o metric.Observer, i metric.Int64Observable, f metric.Float64Observable) {
	o.ObserveInt64(i, 1, metric.WithAttributes(attribute.String("host", lastHost)))   // want `value comes from request Host \(r\.Host\)$`
	o.ObserveFloat64(f, 1, metric.WithAttributes(attribute.String("host", lastHost))) // want `value comes from request Host \(r\.Host\)$`
	o.ObserveInt64(i, 1, metric.WithAttributes(attribute.String("region", "eu")))
}

func observeInt(o metric.Int64Observer) {
	o.Observe(1, metric.WithAttributes(attribute.String("host", lastHost))) // want `value comes from request Host \(r\.Host\)$`
}

func observeFloat(o metric.Float64Observer) {
	o.Observe(1, metric.WithAttributes(attribute.String("host", lastHost))) // want `value comes from request Host \(r\.Host\)$`
}

// A key-value written as a struct literal.
func (m more) literal(w http.ResponseWriter, r *http.Request) {
	m.level.Record(r.Context(), 1, metric.WithAttributes(attribute.KeyValue{Key: "host", Value: attribute.StringValue(r.Host)})) // want `value comes from request Host \(r\.Host\)$`
	m.level.Record(r.Context(), 1, metric.WithAttributes(attribute.KeyValue{Key: "method", Value: attribute.StringValue(r.Method)}))
}
