package headers

import "github.com/gofiber/fiber/v2"

// fiber v2: c.Get(key) and c.GetReqHeaders() read request headers;
// c.GetRespHeader reads the response.
func fiberGet(c *fiber.Ctx) error {
	requests.WithLabelValues(c.Get("X-Tenant")).Inc() // want "unbounded metric label"
	return nil
}

func fiberGetDefault(c *fiber.Ctx) error {
	requests.WithLabelValues(c.Get(fiber.HeaderUserAgent, "unknown")).Inc() // want "unbounded metric label"
	return nil
}

func fiberGetReqHeaders(c *fiber.Ctx) error {
	if vs := c.GetReqHeaders()["X-Tenant"]; len(vs) > 0 {
		requests.WithLabelValues(vs[0]).Inc() // want "unbounded metric label"
	}
	return nil
}

func fiberRespHeader(c *fiber.Ctx) error {
	err := c.Next()
	requests.WithLabelValues(c.GetRespHeader("Content-Type")).Inc()
	return err
}
