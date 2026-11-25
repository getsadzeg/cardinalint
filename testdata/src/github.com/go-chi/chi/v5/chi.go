// Package chi is a minimal stub of github.com/go-chi/chi/v5 for analysistest.
// Signatures follow go-chi/chi v5.5.0 (context.go).
package chi

import (
	"context"
	"net/http"
)

// Context is the default routing context set on the root node of a request context.
type Context struct {
	RoutePatterns []string
}

// RouteContext returns chi's routing Context object from a http.Request Context.
func RouteContext(ctx context.Context) *Context { return nil }

// URLParam returns the url parameter from a http.Request object.
func URLParam(r *http.Request, key string) string { return "" }

// RoutePattern builds the routing pattern string for the particular request,
// for example "/users/{userID}": a route template, not the raw path.
func (x *Context) RoutePattern() string {
	if x == nil {
		return ""
	}
	return ""
}
