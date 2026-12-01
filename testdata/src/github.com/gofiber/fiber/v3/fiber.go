// Package fiber is a minimal stub of github.com/gofiber/fiber/v3 for
// analysistest, only as much as the cases need.
// Signatures follow gofiber/fiber v3.7.0 (app.go, ctx_interface_gen.go,
// router.go). In v3 Ctx is an interface and Matched exists; v2 has no
// Matched.
package fiber

import "github.com/valyala/fasthttp"

type Handler = func(Ctx) error

// Ctx represents the Context which hold the HTTP request and response.
type Ctx interface {
	// Route returns the matched Route struct.
	Route() *Route
	// Matched returns true if the current request path was matched by the router.
	Matched() bool
	// Path returns the path part of the request URL.
	Path(override ...string) string
	// Method returns the HTTP request method.
	Method(override ...string) string
	// The request data of the context.
	BaseURL() string
	FullURL() string
	OriginalURL() string
	Host() string
	Hostname() string
	Subdomains(offset ...int) []string
	Get(key string, defaultValue ...string) string
	GetHeaders() map[string][]string
	GetReqHeaders() map[string][]string
	GetRespHeader(key string, defaultValue ...string) string
	UserAgent() string
	Referer() string
	Origin() string
	Params(key string, defaultValue ...string) string
	IP() string
	IPs() []string
	FullPath() string
	Scheme() string
	Protocol() string
	Request() *fasthttp.Request
	RequestCtx() *fasthttp.RequestCtx
	URI() *fasthttp.URI
	// Next executes the next method in the stack that matches the current route.
	Next() error
}

// Route is a struct that holds all metadata for each registered handler.
type Route struct {
	Method   string    `json:"method"`
	Name     string    `json:"name"`
	Path     string    `json:"path"`
	Params   []string  `json:"params"`
	Handlers []Handler `json:"-"`
}
