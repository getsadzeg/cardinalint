package clientip

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// fiber v2: c.IP(), c.IPs().
func fiberIP(c *fiber.Ctx) error {
	requests.WithLabelValues(c.IP()).Inc() // want `value comes from client address \(c\.IP\(\)\)$`
	return nil
}

func fiberIPs(c *fiber.Ctx) error {
	requests.WithLabelValues(strings.Join(c.IPs(), ",")).Inc() // want `value comes from client address \(c\.IPs\(\)\)$`
	return nil
}

func fiberIPCount(c *fiber.Ctx) error {
	requests.WithLabelValues(strconv.Itoa(len(c.IPs()))).Inc()
	return nil
}
