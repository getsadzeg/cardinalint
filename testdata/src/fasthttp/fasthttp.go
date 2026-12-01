// Package fasthttp covers valyala/fasthttp: ctx.Path(), ctx.Host(),
// ctx.RequestURI() and ctx.URI().Path() are raw ([]byte, converted to string).
package fasthttp

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/valyala/fasthttp"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

func path(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.Path())).Inc() // want `value comes from request URL path \(ctx\.Path\(\)\)$`
}

func host(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.Host())).Inc() // want `value comes from request Host \(ctx\.Host\(\)\)$`
}

func requestURI(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.RequestURI())).Inc() // want `value comes from request URI \(ctx\.RequestURI\(\)\)$`
}

func uriPath(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.URI().Path())).Inc() // want `value comes from request URL path \(ctx\.URI\(\)\.Path\(\)\)$`
}

func method(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.Method())).Inc()
}

func middleware(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		next(ctx)
		requests.WithLabelValues("fixed").Inc()
		requests.WithLabelValues(string(ctx.Path())).Inc() // want `value comes from request URL path \(ctx\.Path\(\)\)$`
	}
}
