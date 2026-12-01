package pathparams

import "github.com/gin-gonic/gin"

// gin: c.Param(key) and the c.Params slice (Key is the name, Value the value).
func ginParam(c *gin.Context) {
	requests.WithLabelValues(c.Param("id")).Inc() // want `value comes from path parameter \(c\.Param\("id"\)\)$`
}

func ginParamsByName(c *gin.Context) {
	requests.WithLabelValues(c.Params.ByName("id")).Inc() // want `value comes from path parameter \(c\.Params\.ByName\("id"\)\)$`
}

func ginParamsRange(c *gin.Context) {
	for _, p := range c.Params {
		requests.WithLabelValues(p.Key).Inc()
		requests.WithLabelValues(p.Value).Inc() // want `value comes from path parameter \(p\.Value\)$`
	}
}

func ginParamKeys(c *gin.Context) {
	for _, p := range c.Params {
		requests.WithLabelValues(p.Key).Inc()
	}
}
