// Package unknown_origin covers values whose origin is not visible in the
// package: exported function parameters with no caller here, interface
// method results, environment, and user callbacks. They are not reported.
package unknown_origin

import (
	"context"
	"os"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, []string{"label"})

// Exported, no caller in this package.
func Record(label string) {
	requests.WithLabelValues(label).Inc()
}

// Unexported, no caller at all.
func record(label string) {
	requests.WithLabelValues(label).Inc()
}

var _ = record

type Labeler interface {
	Label(ctx context.Context) string
}

func FromInterface(ctx context.Context, l Labeler) {
	requests.WithLabelValues(l.Label(ctx)).Inc()
}

func FromEnv() {
	requests.WithLabelValues(os.Getenv("REGION")).Inc()
}

type Options struct {
	LabelFunc func(ctx context.Context) string
}

func FromCallback(ctx context.Context, o Options) {
	requests.WithLabelValues(o.LabelFunc(ctx)).Inc()
}

func FromSlice(lvs []string) {
	requests.WithLabelValues(lvs...).Inc()
}
