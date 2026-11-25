package pathparams

import "github.com/gin-gonic/gin"

// gin: c.Param(key) and the c.Params slice (Key is the name, Value the value).
func ginParam(c *gin.Context) {
	requests.WithLabelValues(c.Param("id")).Inc() // want "unbounded metric label"
}

func ginParamsByName(c *gin.Context) {
	requests.WithLabelValues(c.Params.ByName("id")).Inc() // want "unbounded metric label"
}

func ginParamsRange(c *gin.Context) {
	for _, p := range c.Params {
		requests.WithLabelValues(p.Key).Inc()
		requests.WithLabelValues(p.Value).Inc() // want "unbounded metric label"
	}
}

func ginParamKeys(c *gin.Context) {
	for _, p := range c.Params {
		requests.WithLabelValues(p.Key).Inc()
	}
}
