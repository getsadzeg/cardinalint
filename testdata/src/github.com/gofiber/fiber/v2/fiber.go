// Package fiber is a minimal stub of github.com/gofiber/fiber/v2 for
// analysistest. Signatures follow gofiber/fiber v2.52.16 (ctx.go, router.go, app.go).
package fiber

type Handler = func(*Ctx) error

type Route struct {
	Method string
	Name   string
	Path   string // Original registered route path, for example "/users/:id".
	Params []string
}

type Ctx struct {
	path   string
	route  *Route
	method string
}

// Path returns the path part of the request URL (the raw requested path).
func (c *Ctx) Path(override ...string) string { return c.path }

// OriginalURL contains the original request URL.
func (c *Ctx) OriginalURL() string { return "" }

// Hostname contains the hostname derived from the X-Forwarded-Host or Host HTTP header.
func (c *Ctx) Hostname() string { return "" }

// Route returns the matched Route struct. Note: in v2.52.16, when no route
// is set (fasthttp error handler) it returns a Route whose Path is the raw
// original path.
func (c *Ctx) Route() *Route {
	if c.route == nil {
		return &Route{Path: c.path, Method: c.method}
	}
	return c.route
}

func (c *Ctx) Method(override ...string) string { return c.method }

func (c *Ctx) Next() error { return nil }

func (c *Ctx) Params(key string, defaultValue ...string) string { return "" }
