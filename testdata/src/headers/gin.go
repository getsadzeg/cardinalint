package headers

import "github.com/gin-gonic/gin"

// gin: c.GetHeader(key), c.Request.Header, c.Request.UserAgent().
// c.Get reads the context's key/value store, not a header.
func ginGetHeader(c *gin.Context) {
	requests.WithLabelValues(c.GetHeader("X-Tenant")).Inc() // want "unbounded metric label"
}

func ginRequestHeader(c *gin.Context) {
	c.Next()
	requests.WithLabelValues(c.Request.Header.Get("X-Tenant")).Inc() // want "unbounded metric label"
}

func ginUserAgent(c *gin.Context) {
	requests.WithLabelValues(c.Request.UserAgent()).Inc() // want "unbounded metric label"
}

func ginResponseHeader(c *gin.Context) {
	c.Next()
	requests.WithLabelValues(c.Writer.Header().Get("Content-Type")).Inc()
}

func ginContextStore(c *gin.Context) {
	c.Next()
	if v, ok := c.Get("route"); ok {
		requests.WithLabelValues(v.(string)).Inc()
	}
}
