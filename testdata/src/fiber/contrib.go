package fiber

import (
	fiberv3 "github.com/gofiber/fiber/v3"
)

// gofiber/contrib style (fiber v3, where Ctx is an interface): the route
// label is c.Route().Path only when c.Matched() and the route has
// handlers, a constant otherwise. Middleware, so bounded either way.
// routePattern: https://github.com/gofiber/contrib/blob/d86aa20367369c0a2abfea5d13aebc756c23cd6c/v3/otel/semconv.go#L406-L418
// pathLabel:    https://github.com/gofiber/contrib/blob/d86aa20367369c0a2abfea5d13aebc756c23cd6c/v3/prometheus/prometheus.go#L1370-L1385
func contribRoute(c fiberv3.Ctx) string {
	if !c.Matched() {
		return "unmatched"
	}
	route := c.Route()
	if route == nil || len(route.Handlers) == 0 {
		return "unmatched"
	}
	return route.Path
}

func contribMiddleware(c fiberv3.Ctx) error {
	err := c.Next()
	requests.WithLabelValues(contribRoute(c)).Inc()
	return err
}
