// Package container is a minimal stub of gofr.dev/pkg/gofr/container for
// analysistest. The Metrics interface follows gofr v1.63.1
// (pkg/gofr/container/metrics.go). Label values start at the labels
// parameter, so a -sinks entry names its index.
package container

import "context"

type Metrics interface {
	NewCounter(name, desc string)
	NewHistogram(name, desc string, buckets ...float64)

	IncrementCounter(ctx context.Context, name string, labels ...string)
	DeltaUpDownCounter(ctx context.Context, name string, value float64, labels ...string)
	RecordHistogram(ctx context.Context, name string, value float64, labels ...string)
	SetGauge(name string, value float64, labels ...string)
}
