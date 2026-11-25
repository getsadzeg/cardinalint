// Package ghttp is a minimal stub of github.com/gogf/gf/v2/net/ghttp for
// analysistest. Types follow gogf/gf v2.10.5 (net/ghttp/ghttp.go,
// ghttp_request.go, ghttp_request_param_handler.go).
package ghttp

import "net/http"

// Router object. Uri is the registered route, for example "/user/{id}".
type Router struct {
	Uri    string
	Method string
	Domain string
}

type HandlerFunc = func(r *Request)

type HandlerItem struct {
	Id     int
	Name   string
	Router *Router
}

type HandlerItemParsed struct {
	Handler *HandlerItem
	Values  map[string]string
}

type Response struct {
	Status int
}

// Request is the context object for a request. It embeds the incoming
// *http.Request, so r.URL.Path and r.Host are the raw path and Host header.
type Request struct {
	*http.Request
	Response *Response
	Router   *Router // Matched Router for this request.

	serveHandler *HandlerItemParsed
}

// GetServeHandler retrieves and returns the user defined handler used to serve this request.
func (r *Request) GetServeHandler() *HandlerItemParsed { return r.serveHandler }

// GetHost returns current request host name, which might be a domain or an IP without port.
func (r *Request) GetHost() string { return r.Host }
