package fiber

import (
	"errors"

	"github.com/gofiber/fiber/v2"
)

// More ErrorHandler code checks (see errorhandler.go).

// != 404 only: a 405 still reaches the sink with the raw path.
func errorHandlerNotNotFound(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) && fe.Code != 404 {
		requests.WithLabelValues(c.Route().Path).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	}
	return c.SendStatus(fiber.StatusInternalServerError)
}

// > 404 replaces 405 but not 404 itself.
func errorHandlerAbove404(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	var fe *fiber.Error
	if errors.As(err, &fe) && fe.Code > 404 {
		route = "error"
	}
	requests.WithLabelValues(route).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(fiber.StatusInternalServerError)
}

// 4xx only: 502 still reaches the sink with the raw path.
func errorHandlerClientErrors(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	var fe *fiber.Error
	if errors.As(err, &fe) && fe.Code >= 400 && fe.Code < 500 {
		route = "client_error"
	}
	requests.WithLabelValues(route).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(fiber.StatusInternalServerError)
}

// 413 is missing from a list that has every other code.
func errorHandlerNoTooLarge(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	var fe *fiber.Error
	if errors.As(err, &fe) {
		switch fe.Code {
		case 400, 404, 405, 408, 431, 501, 502:
			route = "error"
		}
	}
	requests.WithLabelValues(route).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(fiber.StatusInternalServerError)
}

// Guard: every code by name.
func errorHandlerEachCode(c *fiber.Ctx, err error) error {
	route := c.Route().Path
	var fe *fiber.Error
	if errors.As(err, &fe) {
		switch fe.Code {
		case 400, 404, 405, 408, 413, 431, 501, 502:
			route = "error"
		}
	}
	requests.WithLabelValues(route).Inc()
	return c.SendStatus(fiber.StatusInternalServerError)
}

// Guard: only errors that are not a *fiber.Error, which come from handlers.
func errorHandlerOtherErrors(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if !errors.As(err, &fe) {
		requests.WithLabelValues(c.Route().Path).Inc()
	}
	return c.SendStatus(fiber.StatusInternalServerError)
}

func newCodeCheckApps() []*fiber.App {
	return []*fiber.App{
		fiber.New(fiber.Config{ErrorHandler: errorHandlerNotNotFound}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerAbove404}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerClientErrors}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerNoTooLarge}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerEachCode}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerOtherErrors}),
	}
}
