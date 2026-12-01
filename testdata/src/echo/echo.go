// Package echo covers labstack/echo v4: c.Path() is a route template;
// c.Request().URL.Path and c.Request().Host are raw.
package echo

import (
	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

func rawPath(c echo.Context) error {
	requests.WithLabelValues(c.Request().URL.Path).Inc() // want `value comes from request URL path \(c\.Request\(\)\.URL\.Path\)$`
	return nil
}

func rawHost(c echo.Context) error {
	requests.WithLabelValues(c.Request().Host).Inc() // want `value comes from request Host \(c\.Request\(\)\.Host\)$`
	return nil
}

func template(c echo.Context) error {
	requests.WithLabelValues(c.Path()).Inc()
	return nil
}

func middleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		err := next(c)
		requests.WithLabelValues(c.Path()).Inc()
		requests.WithLabelValues(c.Request().URL.String()).Inc() // want `value comes from request URL \(c\.Request\(\)\.URL\.String\(\)\)$`
		return err
	}
}

var _ echo.MiddlewareFunc = middleware
