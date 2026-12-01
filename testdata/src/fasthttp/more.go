package fasthttp

import "github.com/valyala/fasthttp"

// Request data read through the URI, the request and its header.

func uri(ctx *fasthttp.RequestCtx) {
	u := ctx.URI()
	requests.WithLabelValues(string(u.PathOriginal())).Inc()    // want `value comes from request URL path \(u\.PathOriginal\(\)\)$`
	requests.WithLabelValues(string(u.LastPathSegment())).Inc() // want `value comes from request URL path \(u\.LastPathSegment\(\)\)$`
	requests.WithLabelValues(string(u.Host())).Inc()            // want `value comes from request Host \(u\.Host\(\)\)$`
	requests.WithLabelValues(string(u.RequestURI())).Inc()      // want `value comes from request URI \(u\.RequestURI\(\)\)$`
	requests.WithLabelValues(string(u.FullURI())).Inc()         // want `value comes from request URL \(u\.FullURI\(\)\)$`
	requests.WithLabelValues(u.String()).Inc()                  // want `value comes from request URL \(u\.String\(\)\)$`
}

func request(ctx *fasthttp.RequestCtx) {
	req := &ctx.Request
	requests.WithLabelValues(string(req.Host())).Inc()       // want `value comes from request Host \(req\.Host\(\)\)$`
	requests.WithLabelValues(string(req.RequestURI())).Inc() // want `value comes from request URI \(req\.RequestURI\(\)\)$`
	requests.WithLabelValues(string(req.URI().Path())).Inc() // want `value comes from request URL path \(req\.URI\(\)\.Path\(\)\)$`
}

func header(ctx *fasthttp.RequestCtx) {
	h := &ctx.Request.Header
	requests.WithLabelValues(string(h.PeekBytes([]byte("X-Tenant")))).Inc() // want `value comes from request header \(h\.PeekBytes\(\[\]byte\("X-Tenant"\)\)\)$`
	for _, v := range h.PeekAll("X-Tenant") {
		requests.WithLabelValues(string(v)).Inc() // want `value comes from request header \(h\.PeekAll\("X-Tenant"\)\)$`
	}
	requests.WithLabelValues(string(h.UserAgent())).Inc()   // want `value comes from request header \(h\.UserAgent\(\)\)$`
	requests.WithLabelValues(string(h.Referer())).Inc()     // want `value comes from request header \(h\.Referer\(\)\)$`
	requests.WithLabelValues(string(h.ContentType())).Inc() // want `value comes from request header \(h\.ContentType\(\)\)$`
	requests.WithLabelValues(string(h.Host())).Inc()        // want `value comes from request Host \(h\.Host\(\)\)$`
	requests.WithLabelValues(string(h.RequestURI())).Inc()  // want `value comes from request URI \(h\.RequestURI\(\)\)$`
	requests.WithLabelValues(string(h.Method())).Inc()
}

// Client requests.

func client() {
	req := fasthttp.AcquireRequest()
	requests.WithLabelValues(string(req.Host())).Inc()
	requests.WithLabelValues(string(req.URI().Path())).Inc()
	requests.WithLabelValues(string(req.Header.UserAgent())).Inc()
}

type transport struct{}

func (transport) RoundTrip(hc *fasthttp.HostClient, req *fasthttp.Request, resp *fasthttp.Response) (bool, error) {
	requests.WithLabelValues(string(req.Host())).Inc()
	requests.WithLabelValues(string(req.URI().Path())).Inc()
	return false, nil
}

var _ fasthttp.RoundTripper = transport{}
