// Package gf covers gogf/gf v2 ghttp: *ghttp.Request embeds *http.Request,
// so r.URL.Path and r.Host are raw; r.Router.Uri and
// r.GetServeHandler().Handler.Router.Uri are the registered route.
package gf

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

func path(r *ghttp.Request) {
	requests.WithLabelValues(r.URL.Path).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func host(r *ghttp.Request) {
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func routerURI(r *ghttp.Request) {
	requests.WithLabelValues(r.Router.Uri).Inc()
}

func serveHandlerURI(r *ghttp.Request) {
	if h := r.GetServeHandler(); h != nil && h.Handler.Router != nil {
		requests.WithLabelValues(h.Handler.Router.Uri).Inc()
	}
}

var _ ghttp.HandlerFunc = path
