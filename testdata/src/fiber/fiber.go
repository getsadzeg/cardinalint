// Package fiber covers gofiber/fiber v2: c.Path(), c.OriginalURL() and
// c.Hostname() are raw; c.Route().Path is the registered route template.
package fiber

import (
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

func path(c *fiber.Ctx) error {
	requests.WithLabelValues(c.Path()).Inc() // want `value comes from request URL path \(c\.Path\(\)\)$`
	return nil
}

func originalURL(c *fiber.Ctx) error {
	requests.WithLabelValues(c.OriginalURL()).Inc() // want `value comes from request URL \(c\.OriginalURL\(\)\)$`
	return nil
}

func hostname(c *fiber.Ctx) error {
	requests.WithLabelValues(c.Hostname()).Inc() // want `value comes from request Host \(c\.Hostname\(\)\)$`
	return nil
}

func route(c *fiber.Ctx) error {
	err := c.Next()
	requests.WithLabelValues(c.Route().Path).Inc()
	return err
}

func method(c *fiber.Ctx) error {
	requests.WithLabelValues(c.Method()).Inc()
	return nil
}

var _ fiber.Handler = path
