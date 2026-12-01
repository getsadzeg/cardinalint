package clientip

import (
	"strconv"

	"github.com/gogf/gf/v2/net/ghttp"
)

// gf v2: r.GetClientIp(), r.GetRemoteIp(), and the embedded r.RemoteAddr.
func gfClientIp(r *ghttp.Request) {
	requests.WithLabelValues(r.GetClientIp()).Inc() // want `value comes from client address \(r\.GetClientIp\(\)\)$`
}

func gfRemoteIp(r *ghttp.Request) {
	requests.WithLabelValues(r.GetRemoteIp()).Inc() // want `value comes from client address \(r\.GetRemoteIp\(\)\)$`
}

func gfRemoteAddr(r *ghttp.Request) {
	requests.WithLabelValues(r.RemoteAddr).Inc() // want `value comes from client address \(r\.RemoteAddr\)$`
}

func gfHasClientIp(r *ghttp.Request) {
	requests.WithLabelValues(strconv.FormatBool(r.GetClientIp() != "")).Inc()
}
