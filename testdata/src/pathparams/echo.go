package pathparams

import "github.com/labstack/echo/v4"

// echo v4: c.Param(name), c.ParamValues(); c.ParamNames() are names.
func echoParam(c echo.Context) error {
	requests.WithLabelValues(c.Param("id")).Inc() // want `value comes from path parameter \(c\.Param\("id"\)\)$`
	return nil
}

func echoParamValues(c echo.Context) error {
	if vals := c.ParamValues(); len(vals) > 0 {
		requests.WithLabelValues(vals[0]).Inc() // want `value comes from path parameter \(c\.ParamValues\(\)\)$`
	}
	return nil
}

func echoParamNames(c echo.Context) error {
	for _, name := range c.ParamNames() {
		requests.WithLabelValues(name).Inc()
	}
	return nil
}
