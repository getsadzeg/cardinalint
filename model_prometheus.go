package cardinalint

const prometheusPkg = "github.com/prometheus/client_golang/prometheus"

// prometheusModel describes client_golang: every vector method that takes
// label values or a Labels map, and the const-metric constructors.
var prometheusModel = model{
	sinks: prometheusSinks(),
}

func prometheusSinks() []sinkRule {
	var sinks []sinkRule
	vecs := []string{"CounterVec", "GaugeVec", "HistogramVec", "SummaryVec", "MetricVec", "ObserverVec"}
	labelMethods := []string{
		"WithLabelValues", "GetMetricWithLabelValues",
		"With", "GetMetricWith",
		"CurryWith", "MustCurryWith",
	}
	for _, vec := range vecs {
		for _, name := range labelMethods {
			// Operand 0 is the vector; operand 1 is the label values
			// (variadic) or the Labels map.
			sinks = append(sinks, sinkRule{m: method(prometheusPkg, vec, name), from: 1})
		}
	}
	// NewConstMetric(desc, valueType, value, labelValues...) and friends.
	for _, f := range []struct {
		name string
		from int
	}{
		{"NewConstMetric", 3},
		{"MustNewConstMetric", 3},
		{"NewConstMetricWithCreatedTimestamp", 4},
		{"MustNewConstMetricWithCreatedTimestamp", 4},
		{"NewConstHistogram", 4},
		{"MustNewConstHistogram", 4},
		{"NewConstHistogramWithCreatedTimestamp", 5},
		{"MustNewConstHistogramWithCreatedTimestamp", 5},
		{"NewConstSummary", 4},
		{"MustNewConstSummary", 4},
	} {
		sinks = append(sinks, sinkRule{m: fn(prometheusPkg, f.name), from: f.from})
	}
	return sinks
}
