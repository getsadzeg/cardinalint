// Package ghttp is a minimal stub of github.com/gogf/gf/v2/net/ghttp for
// analysistest. Types follow gogf/gf v2.10.5 (net/ghttp/ghttp.go,
// ghttp_request.go, ghttp_request_param_handler.go,
// ghttp_request_param_router.go).
package ghttp

import (
	"net/http"

	"github.com/gogf/gf/v2/container/gvar"
)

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
	routerMap    map[string]string
}

// GetServeHandler retrieves and returns the user defined handler used to serve this request.
func (r *Request) GetServeHandler() *HandlerItemParsed { return r.serveHandler }

// GetHost returns current request host name, which might be a domain or an IP without port.
func (r *Request) GetHost() string { return r.Host }

// GetHeader retrieves and returns the header value with given `key`.
func (r *Request) GetHeader(key string, def ...string) string { return r.Header.Get(key) }

// GetClientIp returns the client ip of this request without port
// (X-Forwarded-For, then other client-IP headers, then RemoteAddr).
func (r *Request) GetClientIp() string { return r.GetRemoteIp() }

// GetRemoteIp returns the ip from RemoteAddr.
func (r *Request) GetRemoteIp() string { return r.RemoteAddr }

// GetRouterMap retrieves and returns a copy of the router map (path
// parameter name -> value).
func (r *Request) GetRouterMap() map[string]string { return r.routerMap }

// GetRouter retrieves and returns the router value with given key name `key`.
func (r *Request) GetRouter(key string, def ...any) *gvar.Var { return gvar.New(r.routerMap[key]) }

// GetUrl returns current URL of this request.
func (r *Request) GetUrl() string { return "" }

// GetReferer returns referer of this request.
func (r *Request) GetReferer() string { return r.Header.Get("Referer") }

// GetSchema returns the schema of this request ("http" or "https").
func (r *Request) GetSchema() string { return "http" }
