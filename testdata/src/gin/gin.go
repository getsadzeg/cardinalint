// Package gin covers gin: c.FullPath() is a route template;
// c.Request.URL.Path and c.Request.Host are raw.
package gin

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

func rawPath(c *gin.Context) {
	c.Next()
	requests.WithLabelValues(c.Request.URL.Path).Inc() // want `value comes from request URL path \(c\.Request\.URL\.Path\)$`
}

func rawHost(c *gin.Context) {
	requests.WithLabelValues(c.Request.Host).Inc() // want `value comes from request Host \(c\.Request\.Host\)$`
}

func fullPath(c *gin.Context) {
	c.Next()
	requests.WithLabelValues(c.FullPath()).Inc()
}

func methodAndHandler(c *gin.Context) {
	requests.WithLabelValues(c.Request.Method).Inc()
	requests.WithLabelValues(c.HandlerName()).Inc()
}

func middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		requests.WithLabelValues(c.Request.URL.Path).Inc() // want `value comes from request URL path \(c\.Request\.URL\.Path\)$`
	}
}
