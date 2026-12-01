package fiber

import (
	"errors"

	"github.com/gofiber/fiber/v2"
)

// c.Route().Path is bounded everywhere except in a function registered as
// the app's ErrorHandler through fiber.Config{ErrorHandler: ...} in this
// package. For a request that matched no route it is the raw path there
// when no middleware ran, and the last middleware's mount path ("/")
// otherwise; the error is a *fiber.Error with Code 404, or 405 when the path
// is registered under another method (testdata/witness/fiberroute). It is
// also the raw path when the server rejects a request before routing it, for
// example with 413 for a large body.
//
// The value is bounded only on paths where a branch replaced it with a
// constant for each of those codes, as fe.Code >= 400 does, with fe from
// errors.As or a type assertion to *fiber.Error.

// ErrorHandler as a func literal.
func errorHandlerLiteral() *fiber.App {
	return fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			requests.WithLabelValues(c.Route().Path).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
			return c.SendStatus(fiber.StatusInternalServerError)
		},
	})
}

// ErrorHandler as a named func of this package.
func errorHandlerNamed(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	requests.WithLabelValues(route).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(fiber.StatusInternalServerError)
}

// errors.Is(err, fiber.ErrNotFound) is not a guard: the router returns a
// fresh *fiber.Error for 404, not the ErrNotFound sentinel, and *fiber.Error
// has no Is method, so this branch never runs for an unmatched request.
func errorHandlerIs(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	if errors.Is(err, fiber.ErrNotFound) {
		route = "not_found"
	}
	requests.WithLabelValues(route).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(fiber.StatusInternalServerError)
}

// 404 only: a POST to a GET-only route (405) keeps the raw path.
func errorHandlerNotFoundOnly(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	code := fiber.StatusInternalServerError
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
		if fe.Code == fiber.StatusNotFound {
			route = "not_found"
		}
	}
	requests.WithLabelValues(route).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(code)
}

// 405 only.
func errorHandlerMethodNotAllowedOnly(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	if fe, ok := err.(*fiber.Error); ok && fe.Code == 405 {
		route = "method_not_allowed"
	}
	requests.WithLabelValues(route).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(fiber.StatusInternalServerError)
}

// Another code covers neither.
func errorHandlerOtherCode(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	var fe *fiber.Error
	if errors.As(err, &fe) && fe.Code == fiber.StatusInternalServerError {
		route = "internal_error"
	}
	requests.WithLabelValues(route).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(fiber.StatusInternalServerError)
}

// errors.As, 404 and 405 only: a rejected request keeps the raw path.
func errorHandlerAsBoth(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	code := fiber.StatusInternalServerError
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
		if fe.Code == fiber.StatusNotFound || fe.Code == fiber.StatusMethodNotAllowed {
			route = "unmatched"
		}
	}
	requests.WithLabelValues(route).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(code)
}

// Type assertion, 404 and 405 only.
func errorHandlerAssertBoth(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	if fe, ok := err.(*fiber.Error); ok && (fe.Code == 404 || fe.Code == 405) {
		route = "unmatched"
	}
	requests.WithLabelValues(route).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(fiber.StatusInternalServerError)
}

// Guard: a range that includes every such code.
func errorHandlerRange(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	var fe *fiber.Error
	if errors.As(err, &fe) && fe.Code >= 400 {
		route = "client_or_server_error"
	}
	requests.WithLabelValues(route).Inc()
	return c.SendStatus(fiber.StatusInternalServerError)
}

// The same app's middleware (after c.Next()) and route handler see the
// matched template or the middleware's mount path: bounded.
func middlewareAfterNext(c *fiber.Ctx) error {
	err := c.Next()
	requests.WithLabelValues(c.Route().Path).Inc()
	return err
}

func routeHandler(c *fiber.Ctx) error {
	requests.WithLabelValues(c.Route().Path).Inc()
	return c.SendStatus(200)
}

func newApp() *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: errorHandlerNamed})
	app.Use(middlewareAfterNext)
	app.Get("/users/:id", routeHandler)
	return app
}

func newGuardedApps() []*fiber.App {
	return []*fiber.App{
		fiber.New(fiber.Config{ErrorHandler: errorHandlerIs}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerNotFoundOnly}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerMethodNotAllowedOnly}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerOtherCode}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerAsBoth}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerAssertBoth}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerRange}),
	}
}
