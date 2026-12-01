// Package fiber is a minimal stub of github.com/gofiber/fiber/v2 for
// analysistest. Signatures follow gofiber/fiber v2.52.16 (ctx.go, router.go,
// app.go, helpers.go).
package fiber

import "github.com/valyala/fasthttp"

type Handler = func(*Ctx) error

// ErrorHandler defines a function that will process all errors returned
// from any handlers in the stack.
type ErrorHandler = func(*Ctx, error) error

const (
	StatusNotFound            = 404
	StatusMethodNotAllowed    = 405
	StatusInternalServerError = 500

	HeaderUserAgent = "User-Agent"
)

// Error represents an error that occurred while handling a request.
type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string { return e.Message }

// NewError creates a new Error instance with an optional message.
func NewError(code int, message ...string) *Error { return &Error{Code: code} }

// Sentinel errors (helpers.go). The router does NOT return ErrNotFound for
// an unmatched request: it returns a fresh NewError(StatusNotFound, "Cannot
// GET /path") (router.go), so errors.Is(err, ErrNotFound) is false there.
// For a path registered only under other methods it returns the
// ErrMethodNotAllowed sentinel itself.
var (
	ErrNotFound         = NewError(StatusNotFound)
	ErrMethodNotAllowed = NewError(StatusMethodNotAllowed)
)

// Config is a struct holding the server settings.
type Config struct {
	// ErrorHandler is executed when an error is returned from fiber.Handler.
	ErrorHandler ErrorHandler `json:"-"`
}

// Router defines all router handle interface, including app and group router.
type Router interface {
	Use(args ...interface{}) Router
	Get(path string, handlers ...Handler) Router
}

type Route struct {
	Method   string
	Name     string
	Path     string   // Original registered route path, for example "/users/:id".
	Params   []string // Case sensitive param keys (names from the route).
	Handlers []Handler
}

type App struct {
	stack  [][]*Route
	config Config
}

// New creates a new Fiber named instance.
func New(config ...Config) *App {
	app := &App{}
	if len(config) > 0 {
		app.config = config[0]
	}
	return app
}

// Use registers a middleware route that will match requests with the
// provided prefix (optional, "/" by default).
func (app *App) Use(args ...interface{}) Router { return app }

// Get registers a route for GET methods.
func (app *App) Get(path string, handlers ...Handler) Router { return app }

// ErrorHandler is the application's method in charge of finding the
// appropriate handler for the given request.
func (app *App) ErrorHandler(ctx *Ctx, err error) error { return app.config.ErrorHandler(ctx, err) }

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
// "/"), and so it is in the ErrorHandler of an app with middleware. Only
// when no route ran at all (the ErrorHandler of an app without middleware)
// is c.route nil, and then Path is the raw original path. The ErrorHandler
// then receives a *Error with Code 404, or ErrMethodNotAllowed (405) when
// the path is registered under another method. testdata/witness/fiberroute
// shows this at runtime.
func (c *Ctx) Route() *Route {
	if c.route == nil {
		return &Route{Path: c.path, Method: c.method}
	}
	return c.route
}

func (c *Ctx) Method(override ...string) string { return c.method }

func (c *Ctx) Next() error { return nil }

// SendStatus sets the HTTP status code.
func (c *Ctx) SendStatus(status int) error { return nil }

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

// BaseURL returns (protocol + host + base path).
func (c *Ctx) BaseURL() string { return "" }

// Subdomains returns a string slice of subdomains in the domain name of the request.
func (c *Ctx) Subdomains(offset ...int) []string { return nil }

// Context returns *fasthttp.RequestCtx that carries a deadline, a
// cancellation signal, and other values across API boundaries.
func (c *Ctx) Context() *fasthttp.RequestCtx { return nil }

// Request return the *fasthttp.Request object.
func (c *Ctx) Request() *fasthttp.Request { return nil }
