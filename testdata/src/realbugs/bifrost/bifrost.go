// Package bifrost is a minimized rewrite of the maximhq/bifrost telemetry
// plugin before its cardinality fix (93d85b0): the raw fasthttp path goes
// into a label map, the map is turned into an ordered slice, and the slice is
// spread into WithLabelValues and into a variadic helper.
//
// origin: https://github.com/maximhq/bifrost/blob/5de1545c70a1fd2aa0a96873fdfa0022508d249f/plugins/telemetry/utils.go#L35
// slice:  https://github.com/maximhq/bifrost/blob/5de1545c70a1fd2aa0a96873fdfa0022508d249f/plugins/telemetry/utils.go#L17
// sink:   https://github.com/maximhq/bifrost/blob/5de1545c70a1fd2aa0a96873fdfa0022508d249f/plugins/telemetry/main.go#L637
// helper: https://github.com/maximhq/bifrost/blob/5de1545c70a1fd2aa0a96873fdfa0022508d249f/plugins/telemetry/utils.go#L78
package bifrost

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/valyala/fasthttp"
)

type Plugin struct {
	customLabels  []string
	requestsTotal *prometheus.CounterVec
	duration      *prometheus.HistogramVec
	requestSize   *prometheus.HistogramVec
}

func labelValues(expected []string, kv map[string]string) []string {
	values := make([]string, len(expected))
	for i, label := range expected {
		if v, ok := kv[label]; ok {
			values[i] = v
		} else {
			values[i] = ""
		}
	}
	return values
}

func collectKeyValues(ctx *fasthttp.RequestCtx) map[string]string {
	return map[string]string{
		"path":   string(ctx.Path()),
		"method": string(ctx.Method()),
	}
}

func safeObserve(h *prometheus.HistogramVec, value float64, labels ...string) {
	if value > 0 {
		if m, err := h.GetMetricWithLabelValues(labels...); err == nil { // want `value comes from request URL path \(ctx\.Path\(\)\)$`
			m.Observe(value)
		}
	}
}

func (p *Plugin) HTTPMiddleware(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		start := time.Now()
		kv := collectKeyValues(ctx)
		next(ctx)
		kv["status"] = strconv.Itoa(ctx.Response.StatusCode())
		lvs := labelValues(append([]string{"path", "method", "status"}, p.customLabels...), kv)
		p.requestsTotal.WithLabelValues(lvs...).Inc()                           // want `value comes from request URL path \(ctx\.Path\(\)\)$`
		p.duration.WithLabelValues(lvs...).Observe(time.Since(start).Seconds()) // want `value comes from request URL path \(ctx\.Path\(\)\)$`
		safeObserve(p.requestSize, 1, lvs...)
	}
}
