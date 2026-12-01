package prometheusapis

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Const-metric constructors: the label values follow the other arguments.

var desc = prometheus.NewDesc("d", "", []string{"path"}, nil)

func constMetrics(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	prometheus.NewConstMetric(desc, prometheus.GaugeValue, 1, r.Host)                                    // want `value comes from request Host \(r\.Host\)$`
	prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, 1, r.URL.Path)                            // want `value comes from request URL path \(r\.URL\.Path\)$`
	prometheus.NewConstMetricWithCreatedTimestamp(desc, prometheus.CounterValue, 1, now, r.Host)         // want `value comes from request Host \(r\.Host\)$`
	prometheus.MustNewConstMetricWithCreatedTimestamp(desc, prometheus.CounterValue, 1, now, r.URL.Path) // want `value comes from request URL path \(r\.URL\.Path\)$`
	prometheus.NewConstHistogram(desc, 1, 1, nil, r.Host)                                                // want `value comes from request Host \(r\.Host\)$`
	prometheus.MustNewConstHistogram(desc, 1, 1, nil, r.URL.Path)                                        // want `value comes from request URL path \(r\.URL\.Path\)$`
	prometheus.NewConstHistogramWithCreatedTimestamp(desc, 1, 1, nil, now, r.Host)                       // want `value comes from request Host \(r\.Host\)$`
	prometheus.MustNewConstHistogramWithCreatedTimestamp(desc, 1, 1, nil, now, r.URL.Path)               // want `value comes from request URL path \(r\.URL\.Path\)$`
	prometheus.NewConstSummary(desc, 1, 1, nil, r.Host)                                                  // want `value comes from request Host \(r\.Host\)$`
	prometheus.MustNewConstSummary(desc, 1, 1, nil, r.URL.Path)                                          // want `value comes from request URL path \(r\.URL\.Path\)$`
	prometheus.MustNewConstMetric(prometheus.NewDesc(r.Host, "", nil, nil), prometheus.GaugeValue, 1, r.Method)
}

// The remaining vector methods.

func vectors(v prometheus.ObserverVec, w http.ResponseWriter, r *http.Request) {
	labels := prometheus.Labels{"path": r.Host}
	v.WithLabelValues(r.Host).Observe(1)      // want `value comes from request Host \(r\.Host\)$`
	v.With(labels).Observe(1)                 // want `value comes from request Host \(r\.Host\)$`
	_, _ = v.GetMetricWithLabelValues(r.Host) // want `value comes from request Host \(r\.Host\)$`
	_, _ = v.GetMetricWith(labels)            // want `value comes from request Host \(r\.Host\)$`
	_, _ = v.CurryWith(labels)                // want `value comes from request Host \(r\.Host\)$`
	v.MustCurryWith(labels)                   // want `value comes from request Host \(r\.Host\)$`
	v.With(prometheus.Labels{"path": r.Pattern}).Observe(1)
	_, _ = counter.GetMetricWith(labels)                   // want `value comes from request Host \(r\.Host\)$`
	_, _ = gauge.GetMetricWithLabelValues(r.Host, "200")   // want `value comes from request Host \(r\.Host\)$`
	gauge.MustCurryWith(labels)                            // want `value comes from request Host \(r\.Host\)$`
	_, _ = histogram.GetMetricWith(labels)                 // want `value comes from request Host \(r\.Host\)$`
	histogram.MustCurryWith(labels)                        // want `value comes from request Host \(r\.Host\)$`
	_, _ = summary.GetMetricWithLabelValues(r.Host, "200") // want `value comes from request Host \(r\.Host\)$`
	_, _ = summary.CurryWith(labels)                       // want `value comes from request Host \(r\.Host\)$`
}

// The second label value.
func secondValue(w http.ResponseWriter, r *http.Request) {
	counter.WithLabelValues(r.Method, r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}
