// Package fiber is a minimal stub of github.com/gofiber/fiber/v2 for
// analysistest. Signatures follow gofiber/fiber v2.52.16 (ctx.go, router.go,
// app.go, helpers.go).
package fiber

import "github.com/valyala/fasthttp"

type Handler = func(*Ctx) error

const (
	StatusNotFound            = 404
	StatusInternalServerError = 500

	HeaderUserAgent = "User-Agent"
)

// Error represents an error that occurred while handling a request.
type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string { return e.Message }

type Route struct {
	Method   string
	Name     string
	Path     string   // Original registered route path, for example "/users/:id".
	Params   []string // Case sensitive param keys (names from the route).
	Handlers []Handler
}

type App struct {
	stack [][]*Route
}

// GetRoutes returns all registered routes.
func (app *App) GetRoutes(filterUseOption ...bool) []Route { return nil }

// Stack returns the raw router stack.
func (app *App) Stack() [][]*Route { return app.stack }

type Ctx struct {
	app    *App
	path   string
	route  *Route
	method string
	resp   fasthttp.Response
}

// App returns the *App reference to the instance of the Fiber application.
func (c *Ctx) App() *App { return c.app }

// Response return the *fasthttp.Response object.
func (c *Ctx) Response() *fasthttp.Response { return &c.resp }

// Path returns the path part of the request URL (the raw requested path).
func (c *Ctx) Path(override ...string) string { return c.path }

// OriginalURL contains the original request URL.
func (c *Ctx) OriginalURL() string { return "" }

// Hostname contains the hostname derived from the X-Forwarded-Host or Host HTTP header.
func (c *Ctx) Hostname() string { return "" }

// Route returns the matched Route struct. In v2.52.16, c.route is the last
// route whose handler ran: in a middleware after c.Next() on a request that
// matched no route, that is the middleware's own route (for app.Use, Path
// "/"). Only when no route ran at all (the ErrorHandler of an app without
// middleware) is c.route nil, and then Path is the raw original path.
// testdata/witness/fiberroute shows both at runtime.
func (c *Ctx) Route() *Route {
	if c.route == nil {
		return &Route{Path: c.path, Method: c.method}
	}
	return c.route
}

func (c *Ctx) Method(override ...string) string { return c.method }

func (c *Ctx) Next() error { return nil }

// Params is used to get the route parameters.
func (c *Ctx) Params(key string, defaultValue ...string) string { return "" }

// AllParams is used to get all route parameters.
func (c *Ctx) AllParams() map[string]string { return nil }

// Get returns the HTTP request header specified by field.
func (c *Ctx) Get(key string, defaultValue ...string) string { return "" }

// GetReqHeaders returns the HTTP request headers.
func (c *Ctx) GetReqHeaders() map[string][]string { return nil }

// GetRespHeader returns the HTTP response header specified by field.
func (c *Ctx) GetRespHeader(key string, defaultValue ...string) string { return "" }

// IP returns the remote IP address of the request (or the ProxyHeader value).
func (c *Ctx) IP() string { return "" }

// IPs returns a string slice of IP addresses specified in the X-Forwarded-For request header.
func (c *Ctx) IPs() []string { return nil }
