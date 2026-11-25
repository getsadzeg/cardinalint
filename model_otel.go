package cardinalint

const (
	otelMetricPkg    = "go.opentelemetry.io/otel/metric"
	otelAttributePkg = "go.opentelemetry.io/otel/attribute"
)

// otelModel describes OpenTelemetry metrics (go.opentelemetry.io/otel/metric
// v1.x): the attributes of a measurement are its labels. They reach an
// instrument as options: metric.WithAttributes(kv...) or
// metric.WithAttributeSet(attribute.NewSet(kv...)), passed to the
// synchronous Add/Record or to an observable callback's Observe*.
//
// Span attributes (go.opentelemetry.io/otel/trace) are per-event data, not
// labels: no trace API is a sink.
var otelModel = model{
	// The attribute package only builds and reads attribute values
	// (attribute.String, Key.String, StringValue, NewSet, Set.ToSlice,
	// ...): every result keeps the data of its operands.
	transformPkgs: []string{otelAttributePkg},
	transforms: []transformRule{
		{m: fn(otelMetricPkg, "WithAttributes"), dest: -1},
		{m: fn(otelMetricPkg, "WithAttributeSet"), dest: -1},
	},
	sinks: otelSinks(),
}

func otelSinks() []sinkRule {
	var sinks []sinkRule
	// Add(ctx, incr, options...) and Record(ctx, value, options...):
	// operand 0 is the instrument, so the options start at 3.
	for _, inst := range []string{"Int64Counter", "Float64Counter", "Int64UpDownCounter", "Float64UpDownCounter"} {
		sinks = append(sinks, sinkRule{m: method(otelMetricPkg, inst, "Add"), from: 3})
	}
	for _, inst := range []string{"Int64Histogram", "Float64Histogram", "Int64Gauge", "Float64Gauge"} {
		sinks = append(sinks, sinkRule{m: method(otelMetricPkg, inst, "Record"), from: 3})
	}
	// Observable callbacks: Int64Observer.Observe(value, options...) and
	// Observer.ObserveInt64(instrument, value, options...).
	for _, obs := range []string{"Int64Observer", "Float64Observer"} {
		sinks = append(sinks, sinkRule{m: method(otelMetricPkg, obs, "Observe"), from: 2})
	}
	for _, name := range []string{"ObserveInt64", "ObserveFloat64"} {
		sinks = append(sinks, sinkRule{m: method(otelMetricPkg, "Observer", name), from: 3})
	}
	return sinks
}
