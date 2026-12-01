package fiber

import fiberv3 "github.com/gofiber/fiber/v3"

// fiber v3, where Ctx is an interface.
func v3(c fiberv3.Ctx) error {
	requests.WithLabelValues(c.Path()).Inc()                       // want `value comes from request URL path \(c\.Path\(\)\)$`
	requests.WithLabelValues(c.OriginalURL()).Inc()                // want `value comes from request URL \(c\.OriginalURL\(\)\)$`
	requests.WithLabelValues(c.FullURL()).Inc()                    // want `value comes from request URL \(c\.FullURL\(\)\)$`
	requests.WithLabelValues(c.BaseURL()).Inc()                    // want `value comes from request Host \(c\.BaseURL\(\)\)$`
	requests.WithLabelValues(c.Host()).Inc()                       // want `value comes from request Host \(c\.Host\(\)\)$`
	requests.WithLabelValues(c.Hostname()).Inc()                   // want `value comes from request Host \(c\.Hostname\(\)\)$`
	requests.WithLabelValues(c.Subdomains()[0]).Inc()              // want `value comes from request Host \(c\.Subdomains\(\)\)$`
	requests.WithLabelValues(c.Get("X-Tenant")).Inc()              // want `value comes from request header \(c\.Get\("X-Tenant"\)\)$`
	requests.WithLabelValues(c.GetHeaders()["X-Tenant"][0]).Inc()  // want `value comes from request header \(c\.GetHeaders\(\)\)$`
	requests.WithLabelValues(c.GetReqHeaders()["X-Team"][0]).Inc() // want `value comes from request header \(c\.GetReqHeaders\(\)\)$`
	requests.WithLabelValues(c.UserAgent()).Inc()                  // want `value comes from request header \(c\.UserAgent\(\)\)$`
	requests.WithLabelValues(c.Referer()).Inc()                    // want `value comes from request header \(c\.Referer\(\)\)$`
	requests.WithLabelValues(c.Origin()).Inc()                     // want `value comes from request header \(c\.Origin\(\)\)$`
	requests.WithLabelValues(c.Params("id")).Inc()                 // want `value comes from path parameter \(c\.Params\("id"\)\)$`
	requests.WithLabelValues(c.IP()).Inc()                         // want `value comes from client address \(c\.IP\(\)\)$`
	requests.WithLabelValues(c.IPs()[0]).Inc()                     // want `value comes from client address \(c\.IPs\(\)\)$`

	requests.WithLabelValues(string(c.Request().Host())).Inc()    // want `value comes from request Host \(c\.Request\(\)\.Host\(\)\)$`
	requests.WithLabelValues(string(c.RequestCtx().Path())).Inc() // want `value comes from request URL path \(c\.RequestCtx\(\)\.Path\(\)\)$`
	requests.WithLabelValues(string(c.URI().FullURI())).Inc()     // want `value comes from request URL \(c\.URI\(\)\.FullURI\(\)\)$`

	requests.WithLabelValues(c.Method()).Inc()
	requests.WithLabelValues(c.FullPath()).Inc()
	requests.WithLabelValues(c.Scheme()).Inc()
	requests.WithLabelValues(c.Protocol()).Inc()
	requests.WithLabelValues(c.GetRespHeader("Content-Type")).Inc()
	return c.Next()
}
