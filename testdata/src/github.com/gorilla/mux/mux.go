// Package mux is a minimal stub of github.com/gorilla/mux for analysistest.
// Signatures follow gorilla/mux v1.8.1 (mux.go, route.go).
package mux

import "net/http"

type Router struct{}

type Route struct{ tpl string }

type RouteMatch struct {
	Route    *Route
	Handler  http.Handler
	Vars     map[string]string
	MatchErr error
}

type MiddlewareFunc func(http.Handler) http.Handler

func NewRouter() *Router { return &Router{} }

// Match attempts to match the given request against the router's registered routes.
func (r *Router) Match(req *http.Request, match *RouteMatch) bool { return false }

// CurrentRoute returns the matched route for the current request, if any.
func CurrentRoute(r *http.Request) *Route { return nil }

// Vars returns the route variables for the current request, if any.
func Vars(r *http.Request) map[string]string { return nil }

// GetPathTemplate returns the template used to build the route match
// (for example "/users/{id}"): a route template, not the raw path.
func (r *Route) GetPathTemplate() (string, error) { return r.tpl, nil }

func (r *Route) GetName() string { return "" }

func (r *Route) GetHandler() http.Handler { return nil }
