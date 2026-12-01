package caller

import (
	"net/http"

	helpers "crosspkg/requests"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

// Requests returned by another package.

func newCall() {
	requests.WithLabelValues(helpers.NewCall().URL.Path).Inc()
	requests.WithLabelValues(helpers.CallURL().Path).Inc()
}

func returnedURL(c *gin.Context) {
	requests.WithLabelValues(helpers.URLOf(c).Path).Inc() // want `value comes from request URL path \(helpers\.URLOf\(c\)\.Path\)$`
}

func returnedHeader(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(helpers.HeaderOf(helpers.NewCall()).Get("X-Tenant")).Inc()
	requests.WithLabelValues(helpers.HeaderOf(r).Get("X-Tenant")).Inc() // want `value comes from request header \(helpers\.HeaderOf\(r\)\.Get\("X-Tenant"\)\)$`
}

func returnedRequest(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(helpers.Traced(helpers.NewCall()).Host).Inc()
	requests.WithLabelValues(helpers.Traced(r).Host).Inc() // want `value comes from request Host \(helpers\.Traced\(r\)\.Host\)$`
}

func rememberedURL(w http.ResponseWriter, r *http.Request) {
	helpers.Remember(r)
	requests.WithLabelValues(helpers.Current().Path).Inc() // want `value comes from request URL path \(helpers\.Current\(\)\.Path\)$`
}

// Values written into a parameter by another package.

func written(w http.ResponseWriter, r *http.Request) {
	m := prometheus.Labels{}
	helpers.Put(m, r)
	requests.With(m).Inc() // want `value comes from request URL path \(r\.URL\.Path\) via requests\.Put$`
	out := prometheus.Labels{}
	helpers.Put(out, helpers.NewCall())
	requests.With(out).Inc()
	set := prometheus.Labels{}
	helpers.Set(set, r.Host)
	requests.With(set).Inc() // want `value comes from request Host \(r\.Host\)$`
	fixed := prometheus.Labels{}
	helpers.Set(fixed, "fixed")
	helpers.SetFixed(fixed)
	requests.With(fixed).Inc()
}

// Parameters returned by another package.

func joined(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(helpers.Join(r.Host, r.URL.Path)).Inc() // want `value comes from request Host \(r\.Host\), request URL path \(r\.URL\.Path\)$`
	requests.WithLabelValues(helpers.Second(r.Host, "fixed")).Inc()
	requests.WithLabelValues(helpers.Second("fixed", r.Host)).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func generic(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(helpers.Pick("fixed", r.Host, r.Method == "GET")).Inc() // want `value comes from request Host \(r\.Host\)$`
	requests.WithLabelValues(helpers.Pick("fixed", "other", r.Method == "GET")).Inc()
}

// A package-level variable of another package.
func remembered(w http.ResponseWriter, r *http.Request) {
	helpers.Store(r)
	requests.WithLabelValues(helpers.Stored()).Inc() // want `value comes from request URL path \(r\.URL\.Path\) via requests\.Stored$`
}

func observedPair(w http.ResponseWriter, r *http.Request) {
	helpers.ObservePair(r.Host, r.URL.Path) // want `value comes from request Host \(r\.Host\), request URL path \(r\.URL\.Path\), passed to a label in requests\.ObservePair$`
	helpers.ObservePair(r.Host, r.Method)   // want `value comes from request Host \(r\.Host\), passed to a label in requests\.ObservePair$`
	helpers.ObservePair(r.Pattern, r.Method)
}
