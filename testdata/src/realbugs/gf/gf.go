// Package gf is a minimized rewrite of gogf/gf ghttp server metrics: the
// server.address attribute is the raw Host header (split at ':'), and
// http.route is the matched router URI with a raw r.URL.Path fallback when
// no handler matched. Values travel through a map[string]any attribute map
// and an attribute slice into an OTel instrument. Upstream the map crosses
// the gmetric interface into the otelmetric adapter; here it stays in one
// package.
//
// origin (host):  https://github.com/gogf/gf/blob/894904776f06cb0933de68333a9733ae30958ae5/net/ghttp/ghttp_server_metric.go#L173
// origin (route): https://github.com/gogf/gf/blob/894904776f06cb0933de68333a9733ae30958ae5/net/ghttp/ghttp_server_metric.go#L180
// sink:           https://github.com/gogf/gf/blob/894904776f06cb0933de68333a9733ae30958ae5/contrib/metric/otelmetric/otelmetric_util.go#L71
package gf

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type AttributeMap map[string]any

type metricManager struct {
	requestTotal    metric.Int64Counter
	requestDuration metric.Float64Histogram
}

func (m *metricManager) attributeMap(r *ghttp.Request) AttributeMap {
	var httpRoute string
	serverAddress, _, _ := strings.Cut(r.Host, ":")
	if h := r.GetServeHandler(); h != nil && h.Handler.Router != nil {
		httpRoute = h.Handler.Router.Uri
	} else {
		httpRoute = r.URL.Path
	}
	return AttributeMap{
		"server.address":      serverAddress,
		"http.route":          httpRoute,
		"http.request.method": r.Method,
	}
}

func toKeyValues(attrs AttributeMap) []attribute.KeyValue {
	kvs := make([]attribute.KeyValue, 0, len(attrs))
	for k, v := range attrs {
		switch val := v.(type) {
		case string:
			kvs = append(kvs, attribute.String(k, val))
		case int:
			kvs = append(kvs, attribute.Int(k, val))
		}
	}
	return kvs
}

func (m *metricManager) HandleRequest(r *ghttp.Request) {
	attrs := toKeyValues(m.attributeMap(r))
	m.requestTotal.Add(r.Context(), 1, metric.WithAttributes(attrs...))         // want `value comes from request Host \(r\.Host\), request URL path \(r\.URL\.Path\)$`
	m.requestDuration.Record(r.Context(), 0.1, metric.WithAttributes(attrs...)) // want `value comes from request Host \(r\.Host\), request URL path \(r\.URL\.Path\)$`
	m.requestTotal.Add(r.Context(), 1, metric.WithAttributes(attribute.String("http.route", r.Router.Uri)))
}

var _ ghttp.HandlerFunc = (&metricManager{}).HandleRequest
