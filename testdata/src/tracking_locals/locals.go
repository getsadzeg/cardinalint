// Package tracking_locals covers flow through local variables and string
// operations inside one function. String-valued stdlib transforms
// (concatenation, fmt.Sprintf, strings.*, string([]byte), strings.Cut)
// keep the value unbounded. Values that are not strings (bool, int from len)
// do not carry it.
package tracking_locals

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

func assignChain(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	q := p
	var label string
	label = q
	requests.WithLabelValues(label).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func concat(w http.ResponseWriter, r *http.Request) {
	label := r.Method + " " + r.URL.Path
	requests.WithLabelValues(label).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func sprintf(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(fmt.Sprintf("%s%s", r.Host, r.URL.Path)).Inc() // want `value comes from request Host \(r\.Host\), request URL path \(r\.URL\.Path\)$`
}

func stringsFuncs(w http.ResponseWriter, r *http.Request) {
	p := strings.ToLower(strings.TrimSuffix(r.URL.Path, "/"))
	requests.WithLabelValues(strings.ToValidUTF8(p, "?")).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func cut(w http.ResponseWriter, r *http.Request) {
	host, _, _ := strings.Cut(r.Host, ":")
	requests.WithLabelValues(host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func bytesRoundTrip(w http.ResponseWriter, r *http.Request) {
	b := []byte(r.URL.Path)
	requests.WithLabelValues(string(b)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func overwritten(w http.ResponseWriter, r *http.Request) {
	label := r.URL.Path
	label = "fixed"
	requests.WithLabelValues(label).Inc()
}

func boolDerived(w http.ResponseWriter, r *http.Request) {
	isAPI := strings.HasPrefix(r.URL.Path, "/api/")
	requests.WithLabelValues(strconv.FormatBool(isAPI)).Inc()
}

func unrelatedLocal(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	_ = p
	requests.WithLabelValues(r.Method).Inc()
}

// The second value reaches the sink in the next iteration.
func nextIteration(w http.ResponseWriter, r *http.Request) {
	label := r.Host
	for i := 0; i < 2; i++ {
		requests.WithLabelValues(label).Inc() // want `value comes from request Host \(r\.Host\), request URL path \(r\.URL\.Path\)$`
		label = r.URL.Path
	}
}
