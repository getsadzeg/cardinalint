// Package requests holds helpers that return request objects to
// crosspkg/caller, or write request data into a parameter: whether a result
// is incoming is decided by the helper, or by the argument at the call.
package requests

import (
	"context"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

var pairs = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "pairs"}, []string{"a", "b"})

// ObservePair passes both parameters to a sink.
func ObservePair(a, b string) { pairs.WithLabelValues(a, b).Inc() }

// NewCall returns a request this program built.
func NewCall() *http.Request {
	req, _ := http.NewRequest(http.MethodGet, "https://api.example.com/", nil)
	return req
}

// CallURL returns the URL of a request this program built.
func CallURL() *url.URL { return NewCall().URL }

// URLOf returns the URL of an incoming request.
func URLOf(c *gin.Context) *url.URL { return c.Request.URL }

// HeaderOf and Traced return what they are given.
func HeaderOf(r *http.Request) http.Header { return r.Header }
func Traced(r *http.Request) *http.Request { return r.WithContext(context.Background()) }

// Put writes request data into its parameter, Set what it is given.
func Put(m map[string]string, r *http.Request) { m["label"] = r.URL.Path }
func Set(m map[string]string, v string)        { m["label"] = v }
func SetFixed(m map[string]string)             { m["label"] = "fixed" }

// Join returns its parameters.
func Join(a, b string) string { return a + "/" + b }

// Second returns only its second parameter.
func Second(a, b string) string { return b }

// Pick is generic.
func Pick[T any](a, b T, first bool) T {
	if first {
		return a
	}
	return b
}

// Stored remembers the last path it was given, in the package.
var stored string

func Store(r *http.Request) { stored = r.URL.Path }
func Stored() string        { return stored }

// Remember keeps the URL of the request it is given, Current returns it.
var current *url.URL

func Remember(r *http.Request) { current = r.URL }
func Current() *url.URL        { return current }
