package headers

import (
	"strconv"

	"github.com/labstack/echo/v4"
)

// echo v4: headers through c.Request().
func echoHeader(c echo.Context) error {
	requests.WithLabelValues(c.Request().Header.Get("X-Tenant")).Inc() // want `value comes from request header \(c\.Request\(\)\.Header\.Get\("X-Tenant"\)\)$`
	return nil
}

func echoReferer(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		err := next(c)
		requests.WithLabelValues(c.Request().Referer()).Inc() // want `value comes from request header \(c\.Request\(\)\.Referer\(\)\)$`
		return err
	}
}

func echoHeaderPresent(c echo.Context) error {
	requests.WithLabelValues(strconv.FormatBool(c.Request().Header.Get("X-Debug") != "")).Inc()
	return nil
}
