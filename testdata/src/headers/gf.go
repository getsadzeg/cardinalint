package headers

import (
	"strconv"

	"github.com/gogf/gf/v2/net/ghttp"
)

// gf v2: r.GetHeader(key) and the embedded r.Header.
func gfGetHeader(r *ghttp.Request) {
	requests.WithLabelValues(r.GetHeader("X-Tenant")).Inc() // want `value comes from request header \(r\.GetHeader\("X-Tenant"\)\)$`
}

func gfEmbeddedHeader(r *ghttp.Request) {
	requests.WithLabelValues(r.Header.Get("X-Tenant")).Inc() // want `value comes from request header \(r\.Header\.Get\("X-Tenant"\)\)$`
}

func gfHeaderPresent(r *ghttp.Request) {
	requests.WithLabelValues(strconv.FormatBool(r.GetHeader("X-Debug") != "")).Inc()
}
