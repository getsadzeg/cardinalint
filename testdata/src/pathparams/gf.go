package pathparams

import (
	"strconv"

	"github.com/gogf/gf/v2/net/ghttp"
)

// gf v2: r.GetRouter(key) and r.GetRouterMap().
func gfGetRouter(r *ghttp.Request) {
	requests.WithLabelValues(r.GetRouter("id").String()).Inc() // want `value comes from path parameter \(r\.GetRouter\("id"\)\)$`
}

func gfGetRouterMap(r *ghttp.Request) {
	requests.WithLabelValues(r.GetRouterMap()["id"]).Inc() // want `value comes from path parameter \(r\.GetRouterMap\(\)\)$`
}

func gfRouterMapSize(r *ghttp.Request) {
	requests.WithLabelValues(strconv.Itoa(len(r.GetRouterMap()))).Inc()
}
