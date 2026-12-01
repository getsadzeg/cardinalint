// Package fasthttp is a minimal stub of github.com/valyala/fasthttp for
// analysistest. Signatures follow valyala/fasthttp v1.80.0 (server.go, uri.go,
// http.go, header.go). Every RequestCtx is a server-side (incoming) request.
package fasthttp

import "net"

type URI struct{ path []byte }

// Path returns URI path, for example "/foo/bar" (the raw requested path).
func (u *URI) Path() []byte { return u.path }

// RequestHeader represents HTTP request header.
type RequestHeader struct{}

// Peek returns header value for the given key.
func (h *RequestHeader) Peek(key string) []byte { return nil }

// PeekAll returns all header value for the given key.
func (h *RequestHeader) PeekAll(key string) [][]byte { return nil }

// UserAgent returns User-Agent header value.
func (h *RequestHeader) UserAgent() []byte { return nil }

// Referer returns Referer header value.
func (h *RequestHeader) Referer() []byte { return nil }

// ResponseHeader represents HTTP response header.
type ResponseHeader struct{}

// Peek returns header value for the given key.
func (h *ResponseHeader) Peek(key string) []byte { return nil }

type Request struct {
	Header RequestHeader
}

type Response struct {
	Header ResponseHeader

	status int
}

func (resp *Response) StatusCode() int { return resp.status }

type RequestCtx struct {
	// Outgoing response.
	Response Response
	// Incoming request.
	Request Request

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

// Referer returns request referer.
func (ctx *RequestCtx) Referer() []byte { return ctx.Request.Header.Referer() }

// UserAgent returns User-Agent header value from the request.
func (ctx *RequestCtx) UserAgent() []byte { return ctx.Request.Header.UserAgent() }

// RemoteAddr returns client address for the given request.
func (ctx *RequestCtx) RemoteAddr() net.Addr { return nil }

// RemoteIP returns the client ip the request came from.
func (ctx *RequestCtx) RemoteIP() net.IP { return nil }

// UserValue returns the value stored via SetUserValue* under the given key.
// Routers store path parameters here, and applications store their own
// values (bifrost stores the route template), so it is not a source.
func (ctx *RequestCtx) UserValue(key any) any { return nil }

func (ctx *RequestCtx) SetUserValue(key, value any) {}

// PathOriginal returns the original path from requestURI.
func (u *URI) PathOriginal() []byte { return nil }

// LastPathSegment returns the last part of uri path after '/'.
func (u *URI) LastPathSegment() []byte { return nil }

// Host returns host part, for example "aaa.com".
func (u *URI) Host() []byte { return nil }

// RequestURI returns RequestURI, i.e. URI without Scheme and Host.
func (u *URI) RequestURI() []byte { return nil }

// FullURI returns full uri in the form {Scheme}://{Host}{RequestURI}#{Hash}.
func (u *URI) FullURI() []byte { return nil }

// String returns full uri.
func (u *URI) String() string { return "" }

// PeekBytes returns header value for the given key.
func (h *RequestHeader) PeekBytes(key []byte) []byte { return nil }

// ContentType returns Content-Type header value.
func (h *RequestHeader) ContentType() []byte { return nil }

// Host returns Host header value.
func (h *RequestHeader) Host() []byte { return nil }

// RequestURI returns RequestURI from the first HTTP request line.
func (h *RequestHeader) RequestURI() []byte { return nil }

// Method returns HTTP request method.
func (h *RequestHeader) Method() []byte { return nil }

// Host returns the host for the given request.
func (req *Request) Host() []byte { return nil }

// RequestURI returns request's URI.
func (req *Request) RequestURI() []byte { return nil }

// URI returns request URI.
func (req *Request) URI() *URI { return nil }

// AcquireRequest returns an empty Request instance from request pool.
func AcquireRequest() *Request { return &Request{} }

// HostClient balances http requests among hosts listed in Addr.
type HostClient struct{}

// RoundTripper wraps every request/response.
type RoundTripper interface {
	RoundTrip(hc *HostClient, req *Request, resp *Response) (retry bool, err error)
}
