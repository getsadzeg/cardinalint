// Package metric is a minimal stub of go.opentelemetry.io/otel/metric
// for analysistest. Signatures follow opentelemetry-go v1.47.0
// (metric/instrument.go, syncint64.go, syncfloat64.go, meter.go). The
// embedded.* marker interfaces are omitted.
package metric

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
)

type AddConfig struct{ attrs attribute.Set }

type RecordConfig struct{ attrs attribute.Set }

type AddOption interface {
	applyAdd(AddConfig) AddConfig
}

type RecordOption interface {
	applyRecord(RecordConfig) RecordConfig
}

type MeasurementOption interface {
	AddOption
	RecordOption
	ObserveOption
}

type attrOpt struct{ set attribute.Set }

func (o attrOpt) applyAdd(c AddConfig) AddConfig          { c.attrs = o.set; return c }
func (o attrOpt) applyRecord(c RecordConfig) RecordConfig { c.attrs = o.set; return c }

// WithAttributeSet sets the attribute Set associated with a measurement.
func WithAttributeSet(attributes attribute.Set) MeasurementOption { return attrOpt{set: attributes} }

// WithAttributes converts attributes into an attribute Set and sets it on a measurement.
func WithAttributes(attributes ...attribute.KeyValue) MeasurementOption {
	return attrOpt{set: attribute.NewSet(attributes...)}
}

type Int64Counter interface {
	Add(ctx context.Context, incr int64, options ...AddOption)
}

type Float64Counter interface {
	Add(ctx context.Context, incr float64, options ...AddOption)
}

type Int64UpDownCounter interface {
	Add(ctx context.Context, incr int64, options ...AddOption)
}

type Int64Histogram interface {
	Record(ctx context.Context, incr int64, options ...RecordOption)
}

type Float64Histogram interface {
	Record(ctx context.Context, incr float64, options ...RecordOption)
}

type Int64CounterOption interface{}

type Float64HistogramOption interface{}

type Meter interface {
	Int64Counter(name string, options ...Int64CounterOption) (Int64Counter, error)
	Float64Histogram(name string, options ...Float64HistogramOption) (Float64Histogram, error)
}

type Float64UpDownCounter interface {
	Add(ctx context.Context, incr float64, options ...AddOption)
}

type Int64Gauge interface {
	Record(ctx context.Context, value int64, options ...RecordOption)
}

type Float64Gauge interface {
	Record(ctx context.Context, value float64, options ...RecordOption)
}

type ObserveConfig struct{ attrs attribute.Set }

type ObserveOption interface {
	applyObserve(ObserveConfig) ObserveConfig
}

func (o attrOpt) applyObserve(c ObserveConfig) ObserveConfig { c.attrs = o.set; return c }

type Int64Observable interface{ int64Observable() }

type Float64Observable interface{ float64Observable() }

type Int64Observer interface {
	Observe(value int64, options ...ObserveOption)
}

type Float64Observer interface {
	Observe(value float64, options ...ObserveOption)
}

type Observer interface {
	ObserveFloat64(obsrv Float64Observable, value float64, opts ...ObserveOption)
	ObserveInt64(obsrv Int64Observable, value int64, opts ...ObserveOption)
}
