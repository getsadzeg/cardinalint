package pathparams

import "github.com/gofiber/fiber/v2"

// fiber v2: c.Params(key), c.AllParams(); c.Route().Params are names.
func fiberParams(c *fiber.Ctx) error {
	requests.WithLabelValues(c.Params("id")).Inc() // want "unbounded metric label"
	return nil
}

func fiberAllParams(c *fiber.Ctx) error {
	requests.WithLabelValues(c.AllParams()["id"]).Inc() // want "unbounded metric label"
	return nil
}

func fiberParamNames(c *fiber.Ctx) error {
	for _, name := range c.Route().Params {
		requests.WithLabelValues(name).Inc()
	}
	return nil
}
