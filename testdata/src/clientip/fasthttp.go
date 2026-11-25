package clientip

import (
	"strconv"

	"github.com/valyala/fasthttp"
)

// fasthttp: ctx.RemoteIP() (net.IP) and ctx.RemoteAddr() (net.Addr), as
// strings through their String methods.
func fasthttpRemoteIP(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(ctx.RemoteIP().String()).Inc() // want "unbounded metric label"
}

func fasthttpRemoteAddr(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		next(ctx)
		requests.WithLabelValues(ctx.RemoteAddr().String()).Inc() // want "unbounded metric label"
	}
}

func fasthttpLoopback(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(strconv.FormatBool(ctx.RemoteIP().IsLoopback())).Inc()
}
