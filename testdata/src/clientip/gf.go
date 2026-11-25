package clientip

import (
	"strconv"

	"github.com/gogf/gf/v2/net/ghttp"
)

// gf v2: r.GetClientIp(), r.GetRemoteIp(), and the embedded r.RemoteAddr.
func gfClientIp(r *ghttp.Request) {
	requests.WithLabelValues(r.GetClientIp()).Inc() // want "unbounded metric label"
}

func gfRemoteIp(r *ghttp.Request) {
	requests.WithLabelValues(r.GetRemoteIp()).Inc() // want "unbounded metric label"
}

func gfRemoteAddr(r *ghttp.Request) {
	requests.WithLabelValues(r.RemoteAddr).Inc() // want "unbounded metric label"
}

func gfHasClientIp(r *ghttp.Request) {
	requests.WithLabelValues(strconv.FormatBool(r.GetClientIp() != "")).Inc()
}
