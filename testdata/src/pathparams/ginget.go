package pathparams

import "github.com/gin-gonic/gin"

func ginParamsGet(c *gin.Context) {
	id, _ := c.Params.Get("id")
	requests.WithLabelValues(id).Inc() // want `value comes from path parameter \(c\.Params\.Get\("id"\)\)$`
}
