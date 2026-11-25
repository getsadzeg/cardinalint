// Package fiber is a minimal stub of github.com/gofiber/fiber/v3 for
// analysistest, only as much as gofiber/contrib's c.Matched() guard needs.
// Signatures follow gofiber/fiber v3.7.0 (app.go, ctx_interface_gen.go,
// router.go). In v3 Ctx is an interface and Matched exists; v2 has no
// Matched.
package fiber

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
