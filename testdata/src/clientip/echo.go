package clientip

import (
	"strconv"

	"github.com/labstack/echo/v4"
)

// echo v4: c.RealIP().
func echoRealIP(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		err := next(c)
		requests.WithLabelValues(c.RealIP()).Inc() // want `value comes from client address \(c\.RealIP\(\)\)$`
		return err
	}
}

func echoHasRealIP(c echo.Context) error {
	requests.WithLabelValues(strconv.FormatBool(c.RealIP() != "")).Inc()
	return nil
}
