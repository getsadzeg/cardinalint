package fiber

import "github.com/gofiber/fiber/v2"

// More ways to register the ErrorHandler.

// A method.
type errorHandlers struct{}

func (errorHandlers) handle(c *fiber.Ctx, err error) error {
	requests.WithLabelValues(c.Route().Path).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(fiber.StatusInternalServerError)
}

// other is not registered.
func (errorHandlers) other(c *fiber.Ctx) error {
	requests.WithLabelValues(c.Route().Path).Inc()
	return c.Next()
}

// A closure inside the handler.
func withClosure(c *fiber.Ctx, err error) error {
	defer func() {
		requests.WithLabelValues(c.Route().Path).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	}()
	return c.SendStatus(fiber.StatusInternalServerError)
}

// Assigned after the config is created.
func assigned(c *fiber.Ctx, err error) error {
	requests.WithLabelValues(c.Route().Path).Inc() // want `value comes from route path in the ErrorHandler \(raw path for unmatched requests\) \(c\.Route\(\)\.Path\)$`
	return c.SendStatus(fiber.StatusInternalServerError)
}

func newRegisteredApps() []*fiber.App {
	var config fiber.Config
	config.ErrorHandler = assigned
	app := fiber.New(config)
	app.Use(errorHandlers{}.other)
	return []*fiber.App{
		app,
		fiber.New(fiber.Config{ErrorHandler: errorHandlers{}.handle}),
		fiber.New(fiber.Config{ErrorHandler: withClosure}),
	}
}
