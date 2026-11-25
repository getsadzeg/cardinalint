// Package fasthttp covers valyala/fasthttp: ctx.Path(), ctx.Host(),
// ctx.RequestURI() and ctx.URI().Path() are raw ([]byte, converted to string).
package fasthttp

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/valyala/fasthttp"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

func path(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.Path())).Inc() // want "unbounded metric label"
}

func host(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.Host())).Inc() // want "unbounded metric label"
}

func requestURI(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.RequestURI())).Inc() // want "unbounded metric label"
}

func uriPath(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.URI().Path())).Inc() // want "unbounded metric label"
}

func method(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.Method())).Inc()
}

func middleware(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		next(ctx)
		requests.WithLabelValues("fixed").Inc()
		requests.WithLabelValues(string(ctx.Path())).Inc() // want "unbounded metric label"
	}
}
