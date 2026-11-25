// Package echo is a minimal stub of github.com/labstack/echo/v4 for analysistest.
// Signatures follow labstack/echo v4.16.6 (context.go, echo.go).
package echo

import "net/http"

type Context interface {
	// Request returns `*http.Request`.
	Request() *http.Request
	// RealIP returns the client's network address.
	RealIP() string
	// Path returns the registered path for the handler, for example
	// "/users/:id" (a route template). Empty for 404s since v4.10.1.
	Path() string
	// Param returns path parameter by name.
	Param(name string) string
}

type HandlerFunc func(c Context) error

type MiddlewareFunc func(next HandlerFunc) HandlerFunc
