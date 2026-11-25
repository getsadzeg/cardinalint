// Package prometheus is a minimal stub of github.com/prometheus/client_golang/prometheus
// for analysistest. Signatures follow client_golang v1.25.0
// (prometheus/counter.go, gauge.go, histogram.go, summary.go, labels.go, observer.go).
package prometheus

// Labels represents a collection of label name -> value mappings.
type Labels map[string]string

// Opts bundles the options for creating most Metric types.
type Opts struct {
	Namespace   string
	Subsystem   string
	Name        string
	Help        string
	ConstLabels Labels
}

type CounterOpts Opts

type GaugeOpts Opts

type HistogramOpts struct {
	Namespace   string
	Subsystem   string
	Name        string
	Help        string
	ConstLabels Labels
	Buckets     []float64
}

type SummaryOpts struct {
	Namespace   string
	Subsystem   string
	Name        string
	Help        string
	ConstLabels Labels
	Objectives  map[float64]float64
}

type Counter interface {
	Inc()
	Add(float64)
}

type Gauge interface {
	Set(float64)
	Inc()
	Dec()
	Add(float64)
	Sub(float64)
}

type Observer interface {
	Observe(float64)
}

type ObserverVec interface {
	GetMetricWith(Labels) (Observer, error)
	GetMetricWithLabelValues(lvs ...string) (Observer, error)
	With(Labels) Observer
	WithLabelValues(...string) Observer
	CurryWith(Labels) (ObserverVec, error)
	MustCurryWith(Labels) ObserverVec
}

type CounterVec struct{}

func NewCounterVec(opts CounterOpts, labelNames []string) *CounterVec { return &CounterVec{} }

func (v *CounterVec) GetMetricWithLabelValues(lvs ...string) (Counter, error) { return nil, nil }
func (v *CounterVec) GetMetricWith(labels Labels) (Counter, error)            { return nil, nil }
func (v *CounterVec) WithLabelValues(lvs ...string) Counter                   { return nil }
func (v *CounterVec) With(labels Labels) Counter                              { return nil }
func (v *CounterVec) CurryWith(labels Labels) (*CounterVec, error)            { return v, nil }
func (v *CounterVec) MustCurryWith(labels Labels) *CounterVec                 { return v }

type GaugeVec struct{}

func NewGaugeVec(opts GaugeOpts, labelNames []string) *GaugeVec { return &GaugeVec{} }

func (v *GaugeVec) GetMetricWithLabelValues(lvs ...string) (Gauge, error) { return nil, nil }
func (v *GaugeVec) GetMetricWith(labels Labels) (Gauge, error)            { return nil, nil }
func (v *GaugeVec) WithLabelValues(lvs ...string) Gauge                   { return nil }
func (v *GaugeVec) With(labels Labels) Gauge                              { return nil }
func (v *GaugeVec) CurryWith(labels Labels) (*GaugeVec, error)            { return v, nil }
func (v *GaugeVec) MustCurryWith(labels Labels) *GaugeVec                 { return v }

type HistogramVec struct{}

func NewHistogramVec(opts HistogramOpts, labelNames []string) *HistogramVec { return &HistogramVec{} }

func (v *HistogramVec) GetMetricWithLabelValues(lvs ...string) (Observer, error) { return nil, nil }
func (v *HistogramVec) GetMetricWith(labels Labels) (Observer, error)            { return nil, nil }
func (v *HistogramVec) WithLabelValues(lvs ...string) Observer                   { return nil }
func (v *HistogramVec) With(labels Labels) Observer                              { return nil }
func (v *HistogramVec) CurryWith(labels Labels) (ObserverVec, error)             { return nil, nil }
func (v *HistogramVec) MustCurryWith(labels Labels) ObserverVec                  { return nil }

type SummaryVec struct{}

func NewSummaryVec(opts SummaryOpts, labelNames []string) *SummaryVec { return &SummaryVec{} }

func (v *SummaryVec) GetMetricWithLabelValues(lvs ...string) (Observer, error) { return nil, nil }
func (v *SummaryVec) GetMetricWith(labels Labels) (Observer, error)            { return nil, nil }
func (v *SummaryVec) WithLabelValues(lvs ...string) Observer                   { return nil }
func (v *SummaryVec) With(labels Labels) Observer                              { return nil }
func (v *SummaryVec) CurryWith(labels Labels) (ObserverVec, error)             { return nil, nil }
func (v *SummaryVec) MustCurryWith(labels Labels) ObserverVec                  { return nil }
