package fiber

import (
	"errors"

	"github.com/gofiber/fiber/v2"
)

// More ErrorHandler code checks (see errorhandler.go) that leave a raw path.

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

func newCodeCheckApps() []*fiber.App {
	return []*fiber.App{
		fiber.New(fiber.Config{ErrorHandler: errorHandlerNotNotFound}),
		fiber.New(fiber.Config{ErrorHandler: errorHandlerAbove404}),
	}
}
