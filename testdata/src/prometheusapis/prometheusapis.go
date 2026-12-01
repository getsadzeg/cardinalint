// Package prometheusapis covers every client_golang sink method on every
// vector type, with a raw value (flag) and a constant (quiet).
package prometheusapis

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	counter   = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "c"}, []string{"path", "code"})
	gauge     = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "g"}, []string{"path", "code"})
	histogram = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "h"}, []string{"path", "code"})
	summary   = prometheus.NewSummaryVec(prometheus.SummaryOpts{Name: "s"}, []string{"path", "code"})
)

func withLabelValues(w http.ResponseWriter, r *http.Request) {
	counter.WithLabelValues(r.URL.Path, "200").Inc()        // want `value comes from request URL path \(r\.URL\.Path\)$`
	gauge.WithLabelValues(r.URL.Path, "200").Inc()          // want `value comes from request URL path \(r\.URL\.Path\)$`
	histogram.WithLabelValues(r.URL.Path, "200").Observe(1) // want `value comes from request URL path \(r\.URL\.Path\)$`
	summary.WithLabelValues(r.URL.Path, "200").Observe(1)   // want `value comes from request URL path \(r\.URL\.Path\)$`

	counter.WithLabelValues("/fixed", "200").Inc()
	gauge.WithLabelValues("/fixed", "200").Inc()
	histogram.WithLabelValues("/fixed", "200").Observe(1)
	summary.WithLabelValues("/fixed", "200").Observe(1)
}

func with(w http.ResponseWriter, r *http.Request) {
	counter.With(prometheus.Labels{"path": r.URL.Path, "code": "200"}).Inc()        // want `value comes from request URL path \(r\.URL\.Path\)$`
	gauge.With(prometheus.Labels{"path": r.URL.Path, "code": "200"}).Inc()          // want `value comes from request URL path \(r\.URL\.Path\)$`
	histogram.With(prometheus.Labels{"path": r.URL.Path, "code": "200"}).Observe(1) // want `value comes from request URL path \(r\.URL\.Path\)$`
	summary.With(prometheus.Labels{"path": r.URL.Path, "code": "200"}).Observe(1)   // want `value comes from request URL path \(r\.URL\.Path\)$`

	counter.With(prometheus.Labels{"path": "/fixed", "code": "200"}).Inc()
	histogram.With(prometheus.Labels{"path": "/fixed", "code": "200"}).Observe(1)
}

func getMetric(w http.ResponseWriter, r *http.Request) {
	if c, err := counter.GetMetricWithLabelValues(r.Host, "200"); err == nil { // want `value comes from request Host \(r\.Host\)$`
		c.Inc()
	}
	if o, err := histogram.GetMetricWithLabelValues(r.Host, "200"); err == nil { // want `value comes from request Host \(r\.Host\)$`
		o.Observe(1)
	}
	if g, err := gauge.GetMetricWith(prometheus.Labels{"path": r.Host, "code": "200"}); err == nil { // want `value comes from request Host \(r\.Host\)$`
		g.Inc()
	}
	if o, err := summary.GetMetricWith(prometheus.Labels{"path": r.Host, "code": "200"}); err == nil { // want `value comes from request Host \(r\.Host\)$`
		o.Observe(1)
	}

	if c, err := counter.GetMetricWithLabelValues("/fixed", "200"); err == nil {
		c.Inc()
	}
	if g, err := gauge.GetMetricWith(prometheus.Labels{"path": "/fixed", "code": "200"}); err == nil {
		g.Inc()
	}
}

// The curry call is the sink. Using the curried vector afterwards with
// constant labels is not reported again.
func curry(w http.ResponseWriter, r *http.Request) {
	curried := counter.MustCurryWith(prometheus.Labels{"path": r.URL.Path}) // want `value comes from request URL path \(r\.URL\.Path\)$`
	curried.WithLabelValues("200").Inc()

	if hv, err := histogram.CurryWith(prometheus.Labels{"path": r.URL.Path}); err == nil { // want `value comes from request URL path \(r\.URL\.Path\)$`
		hv.WithLabelValues("200").Observe(1)
	}
	if gv, err := gauge.CurryWith(prometheus.Labels{"path": r.URL.Path}); err == nil { // want `value comes from request URL path \(r\.URL\.Path\)$`
		gv.WithLabelValues("200").Inc()
	}
	sv := summary.MustCurryWith(prometheus.Labels{"path": r.URL.Path}) // want `value comes from request URL path \(r\.URL\.Path\)$`
	sv.WithLabelValues("200").Observe(1)

	fixed := counter.MustCurryWith(prometheus.Labels{"path": "/fixed"})
	fixed.WithLabelValues("200").Inc()
}

// A Labels map built before the call, and a plain map[string]string
// (assignable to prometheus.Labels).
func labelsVariable(w http.ResponseWriter, r *http.Request) {
	labels := prometheus.Labels{"code": "200"}
	labels["path"] = r.URL.Path
	counter.With(labels).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`

	plain := map[string]string{"path": r.Host, "code": "200"}
	counter.With(plain).Inc() // want `value comes from request Host \(r\.Host\)$`

	ok := prometheus.Labels{"path": "/fixed"}
	ok["code"] = "200"
	counter.With(ok).Inc()
}
