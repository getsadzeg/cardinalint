// Package fasthttp is a minimal stub of github.com/valyala/fasthttp for
// analysistest. Signatures follow valyala/fasthttp v1.80.0 (server.go, uri.go,
// http.go). Every RequestCtx is a server-side (incoming) request.
package fasthttp

type URI struct{ path []byte }

// Path returns URI path, for example "/foo/bar" (the raw requested path).
func (u *URI) Path() []byte { return u.path }

type Response struct{ status int }

func (resp *Response) StatusCode() int { return resp.status }

type RequestCtx struct {
	Response Response

	uri URI
}

type RequestHandler func(ctx *RequestCtx)

// Path returns requested path.
func (ctx *RequestCtx) Path() []byte { return ctx.URI().Path() }

// Host returns requested host.
func (ctx *RequestCtx) Host() []byte { return nil }

// RequestURI returns RequestURI.
func (ctx *RequestCtx) RequestURI() []byte { return nil }

// URI returns requested uri.
func (ctx *RequestCtx) URI() *URI { return &ctx.uri }

// Method return request method.
func (ctx *RequestCtx) Method() []byte { return nil }

func (ctx *RequestCtx) UserValue(key any) any { return nil }

func (ctx *RequestCtx) SetUserValue(key, value any) {}
