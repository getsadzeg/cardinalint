package fiber

import "github.com/gofiber/fiber/v2"

// More request data of a fiber v2 context, and the fasthttp objects under it.
func more(c *fiber.Ctx) error {
	requests.WithLabelValues(c.BaseURL()).Inc()       // want `value comes from request Host \(c\.BaseURL\(\)\)$`
	requests.WithLabelValues(c.Subdomains()[0]).Inc() // want `value comes from request Host \(c\.Subdomains\(\)\)$`

	requests.WithLabelValues(string(c.Context().Path())).Inc()             // want `value comes from request URL path \(c\.Context\(\)\.Path\(\)\)$`
	requests.WithLabelValues(string(c.Request().Host())).Inc()             // want `value comes from request Host \(c\.Request\(\)\.Host\(\)\)$`
	requests.WithLabelValues(string(c.Request().Header.UserAgent())).Inc() // want `value comes from request header \(c\.Request\(\)\.Header\.UserAgent\(\)\)$`
	requests.WithLabelValues(c.Route().Name).Inc()
	requests.WithLabelValues(c.Route().Method).Inc()
	return nil
}
