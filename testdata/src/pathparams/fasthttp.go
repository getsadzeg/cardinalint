package pathparams

import "github.com/valyala/fasthttp"

// fasthttp: ctx.UserValue holds whatever the application or router stored;
// bifrost stores the route template there. Not a source.
func fasthttpUserValue(ctx *fasthttp.RequestCtx) {
	route, _ := ctx.UserValue("route").(string)
	requests.WithLabelValues(route).Inc()
}
