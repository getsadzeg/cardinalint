package headers

import "github.com/valyala/fasthttp"

// fasthttp: ctx.Request.Header.Peek, ctx.UserAgent(), ctx.Referer();
// ctx.Response.Header is written by this program.
func fasthttpPeek(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.Request.Header.Peek("X-Tenant"))).Inc() // want `value comes from request header \(ctx\.Request\.Header\.Peek\("X-Tenant"\)\)$`
}

func fasthttpUserAgent(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.UserAgent())).Inc() // want `value comes from request header \(ctx\.UserAgent\(\)\)$`
}

func fasthttpReferer(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		next(ctx)
		requests.WithLabelValues(string(ctx.Referer())).Inc() // want `value comes from request header \(ctx\.Referer\(\)\)$`
	}
}

func fasthttpResponseHeader(ctx *fasthttp.RequestCtx) {
	requests.WithLabelValues(string(ctx.Response.Header.Peek("Content-Type"))).Inc()
}
