// Package trace is a minimal stub of go.opentelemetry.io/otel/trace for
// analysistest. Signatures follow opentelemetry-go v1.47.0 (trace/span.go,
// trace/tracer.go, trace/context.go, trace/config.go).
package trace

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
)

type Span interface {
	End(options ...SpanEndOption)
	SetAttributes(kv ...attribute.KeyValue)
	AddEvent(name string, options ...EventOption)
}

type SpanEndOption interface{}

type EventOption interface{}

type SpanStartOption interface{}

type SpanStartEventOption interface {
	SpanStartOption
	EventOption
}

type attributeOption []attribute.KeyValue

// WithAttributes adds the attributes related to a span life-cycle event.
func WithAttributes(attributes ...attribute.KeyValue) SpanStartEventOption {
	return attributeOption(attributes)
}

type Tracer interface {
	Start(ctx context.Context, spanName string, opts ...SpanStartOption) (context.Context, Span)
}

// SpanFromContext returns the current Span from ctx.
func SpanFromContext(ctx context.Context) Span { return nil }
