// Package lunar is a minimized rewrite of TheLunarCompany/lunar's url metric
// label: the proxied request URL is stored on a request object, read back
// through a provider interface method, and handed to a metrics recorder
// interface whose implementation lives in another package. Without
// -sinks the flow ends at an interface call; with
// -sinks=realbugs/lunar.metricsRecorder.RecordAPICall:1 it is reported.
// Upstream the URL arrives from HAProxy rather than *http.Request; here the
// proxy is a net/http handler so v1 sources apply.
//
// origin: https://github.com/TheLunarCompany/lunar/blob/d93aa16f0e1bc810cbf1c62b880bed2510b38787/proxy/src/services/lunar-engine/streams/types/request.util.go#L200
// helper: https://github.com/TheLunarCompany/lunar/blob/d93aa16f0e1bc810cbf1c62b880bed2510b38787/proxy/src/services/lunar-engine/metrics/labels_manager.go#L141
package lunar

import (
	"context"
	"net/http"
)

type OnRequest struct {
	Method string
	URL    string
}

func (req *OnRequest) GetMethod() string { return req.Method }

func (req *OnRequest) GetURL() string { return req.URL }

// metricsRecorder is implemented in lunar's metrics package.
type metricsRecorder interface {
	RecordAPICall(ctx context.Context, labels ...string)
}

func labelValues(req *OnRequest, labels []string) []string {
	values := make([]string, 0, len(labels))
	for _, label := range labels {
		switch label {
		case "http_method":
			values = append(values, req.GetMethod())
		case "url":
			values = append(values, req.GetURL())
		}
	}
	return values
}

type proxy struct {
	recorder metricsRecorder
	labels   []string
}

func (p *proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	onReq := &OnRequest{Method: r.Method, URL: r.Host + r.URL.String()}
	p.recorder.RecordAPICall(r.Context(), labelValues(onReq, p.labels)...) // want `value comes from request Host \(r\.Host\), request URL \(r\.URL\.String\(\)\)$`
}
