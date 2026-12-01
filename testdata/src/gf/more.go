package gf

import "github.com/gogf/gf/v2/net/ghttp"

func accessors(r *ghttp.Request) {
	requests.WithLabelValues(r.GetHost()).Inc()    // want `value comes from request Host \(r\.GetHost\(\)\)$`
	requests.WithLabelValues(r.GetUrl()).Inc()     // want `value comes from request URL \(r\.GetUrl\(\)\)$`
	requests.WithLabelValues(r.GetReferer()).Inc() // want `value comes from request header \(r\.GetReferer\(\)\)$`
	requests.WithLabelValues(r.GetSchema()).Inc()
	requests.WithLabelValues(r.Router.Method).Inc()
	requests.WithLabelValues(r.Router.Domain).Inc()
}
