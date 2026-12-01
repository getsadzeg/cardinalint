package clientip

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// gin: c.ClientIP(), c.RemoteIP().
func ginClientIP(c *gin.Context) {
	c.Next()
	requests.WithLabelValues(c.ClientIP()).Inc() // want `value comes from client address \(c\.ClientIP\(\)\)$`
}

func ginRemoteIP(c *gin.Context) {
	requests.WithLabelValues(c.RemoteIP()).Inc() // want `value comes from client address \(c\.RemoteIP\(\)\)$`
}

func ginIPFamily(c *gin.Context) {
	family := "ipv4"
	if strings.Contains(c.ClientIP(), ":") {
		family = "ipv6"
	}
	requests.WithLabelValues(family).Inc()
}
