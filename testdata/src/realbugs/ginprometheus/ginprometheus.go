// Package ginprometheus is a minimized rewrite of zsais/go-gin-prometheus:
// the default URL mapping func stored in a struct field returns the raw
// c.Request.URL.Path, and the host label copies c.Request.Host. Both reach
// With(prometheus.Labels{...}). The func is stored in an exported field at
// construction and called per request; its origins are the funcs assigned to
// the field in this package (upstream assigns only the raw default).
//
// origin (url):  https://github.com/zsais/go-gin-prometheus/blob/17e00be7341dc217e6e326661c0b193389ce1fff/middleware.go#L202
// sink (url):    https://github.com/zsais/go-gin-prometheus/blob/17e00be7341dc217e6e326661c0b193389ce1fff/middleware.go#L491
// sink (host):   https://github.com/zsais/go-gin-prometheus/blob/17e00be7341dc217e6e326661c0b193389ce1fff/middleware.go#L497
package ginprometheus

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

type RequestCounterURLLabelMappingFn func(c *gin.Context) string

type Prometheus struct {
	reqCnt *prometheus.CounterVec
	reqDur *prometheus.HistogramVec

	ReqCntURLLabelMappingFn RequestCounterURLLabelMappingFn
	URLLabelFromContext     string
	CustomLabels            map[string]string
}

func NewWithConfig(custom map[string]string) *Prometheus {
	return &Prometheus{
		reqCnt:       prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, []string{"code", "method", "handler", "host", "url"}),
		reqDur:       prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "request_duration_seconds"}, []string{"code", "method", "url"}),
		CustomLabels: custom,
		ReqCntURLLabelMappingFn: func(c *gin.Context) string {
			return c.Request.URL.Path
		},
	}
}

func (p *Prometheus) HandlerFunc() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		status := strconv.Itoa(c.Writer.Status())

		url := p.ReqCntURLLabelMappingFn(c)
		if len(p.URLLabelFromContext) > 0 {
			u, found := c.Get(p.URLLabelFromContext)
			if !found {
				u = "unknown"
			}
			url = u.(string)
		}

		reqDurLabels := prometheus.Labels{
			"code":   status,
			"method": c.Request.Method,
			"url":    url,
		}
		for k, v := range p.CustomLabels {
			reqDurLabels[k] = v
		}
		p.reqDur.With(reqDurLabels).Observe(0.1) // want `value comes from request URL path \(c\.Request\.URL\.Path\)$`

		reqCntLabels := prometheus.Labels{
			"code":    status,
			"method":  c.Request.Method,
			"handler": c.HandlerName(),
			"host":    c.Request.Host,
			"url":     url,
		}
		p.reqCnt.With(reqCntLabels).Inc() // want `value comes from request URL path \(c\.Request\.URL\.Path\), request Host \(c\.Request\.Host\)$`
	}
}
