package headers

import "github.com/gin-gonic/gin"

// gin: c.GetHeader(key), c.Request.Header, c.Request.UserAgent().
// c.Get reads the context's key/value store, not a header.
func ginGetHeader(c *gin.Context) {
	requests.WithLabelValues(c.GetHeader("X-Tenant")).Inc() // want `value comes from request header \(c\.GetHeader\("X-Tenant"\)\)$`
}

func ginRequestHeader(c *gin.Context) {
	c.Next()
	requests.WithLabelValues(c.Request.Header.Get("X-Tenant")).Inc() // want `value comes from request header \(c\.Request\.Header\.Get\("X-Tenant"\)\)$`
}

func ginUserAgent(c *gin.Context) {
	requests.WithLabelValues(c.Request.UserAgent()).Inc() // want `value comes from request header \(c\.Request\.UserAgent\(\)\)$`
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
