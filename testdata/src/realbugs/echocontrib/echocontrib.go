// Package echocontrib is a minimized rewrite of labstack/echo-contrib
// echoprometheus: the url label is c.Path() (route template) but falls back
// to the raw URL path when it is empty (404s, default config), and the host
// label is the raw Host header. Values go into a slice by index and are
// spread into GetMetricWithLabelValues.
//
// origin (url):  https://github.com/labstack/echo-contrib/blob/1c1e57f14f9d4117b1cb3755c5b62067f8f0e312/echoprometheus/prometheus.go#L274
// origin (host): https://github.com/labstack/echo-contrib/blob/1c1e57f14f9d4117b1cb3755c5b62067f8f0e312/echoprometheus/prometheus.go#L282
// sink:          https://github.com/labstack/echo-contrib/blob/1c1e57f14f9d4117b1cb3755c5b62067f8f0e312/echoprometheus/prometheus.go#L287
package echocontrib

import (
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
)

type MiddlewareConfig struct {
	DoNotUseRequestPathFor404 bool
}

type valuer struct {
	index     int
	valueFunc func(c echo.Context, err error) string
}

func NewMiddlewareWithConfig(conf MiddlewareConfig, customValuers []valuer) echo.MiddlewareFunc {
	labelNames := []string{"code", "method", "host", "url"}
	requestCount := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, labelNames)
	requestDuration := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "request_duration_seconds"}, labelNames)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)

			url := c.Path()
			if url == "" && !conf.DoNotUseRequestPathFor404 {
				url = c.Request().URL.Path
			}

			values := make([]string, len(labelNames))
			values[0] = strconv.Itoa(200)
			values[1] = c.Request().Method
			values[2] = c.Request().Host
			values[3] = strings.ToValidUTF8(url, "�")
			for _, cv := range customValuers {
				values[cv.index] = cv.valueFunc(c, err)
			}

			if obs, err := requestDuration.GetMetricWithLabelValues(values...); err == nil { // want `value comes from request URL path \(c\.Request\(\)\.URL\.Path\), request Host \(c\.Request\(\)\.Host\)$`
				obs.Observe(0.1)
			}
			if cnt, err := requestCount.GetMetricWithLabelValues(values...); err == nil { // want `value comes from request URL path \(c\.Request\(\)\.URL\.Path\), request Host \(c\.Request\(\)\.Host\)$`
				cnt.Inc()
			}
			return err
		}
	}
}
