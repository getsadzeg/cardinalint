// Package tracking_values covers the kinds of expressions a value passes
// through on its way to a label.
package tracking_values

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, []string{"label"})

type path string

func (p path) String() string { return string(p) }

func namedType(w http.ResponseWriter, r *http.Request) {
	p := path(r.URL.Path)
	requests.WithLabelValues(string(p)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func namedLabels(w http.ResponseWriter, r *http.Request) {
	m := map[string]string{"label": r.Host}
	requests.With(prometheus.Labels(m)).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// Values held in interfaces.
func inAny(w http.ResponseWriter, r *http.Request) {
	var v any = r.URL.Path
	requests.WithLabelValues(v.(string)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func inAnyCommaOk(w http.ResponseWriter, r *http.Request) {
	var v any = r.URL.Path
	if s, ok := v.(string); ok {
		requests.WithLabelValues(s).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

func narrowed(w http.ResponseWriter, r *http.Request) {
	var s interface {
		fmt.Stringer
		comparable2()
	}
	s = marked{r.URL.Path}
	var v any = fmt.Stringer(s)
	requests.WithLabelValues(v.(marked).s).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

type marked struct{ s string }

func (m marked) String() string { return m.s }
func (m marked) comparable2()   {}

// widened keeps the value through a conversion between interface types.
func widened(w http.ResponseWriter, r *http.Request) {
	var s fmt.Stringer = path(r.Host)
	v := any(s)
	requests.WithLabelValues(string(v.(path))).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func smallest(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(min(r.URL.Path, "/zzz")).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func largest(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(max("/", r.URL.Path)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// A generic conversion.
func text[T string | []byte](v T) string { return string(v) }

func generic(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(text([]byte(r.URL.Path))).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func cutOff(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.URL.Path[1:]).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// An array returned by a call.
func pair(r *http.Request) [2]string { return [2]string{r.Method, r.Host} }

func arrayElement(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(pair(r)[1]).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func arrayOfSlice(w http.ResponseWriter, r *http.Request) {
	parts := []string{r.URL.Path, r.URL.Path}
	fixed := (*[2]string)(parts)
	requests.WithLabelValues(fixed[0]).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// A field of a struct returned by a call.
type info struct{ host, method string }

func infoOf(r *http.Request) info { return info{host: r.Host, method: r.Method} }

func resultField(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(infoOf(r).method).Inc()
	requests.WithLabelValues(infoOf(r).host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func pointer(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	q := &p
	requests.WithLabelValues(*q).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func rangeOverSlice(w http.ResponseWriter, r *http.Request) {
	for _, part := range strings.Split(r.URL.Path, "/") {
		requests.WithLabelValues(part).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

func rangeOverHeader(w http.ResponseWriter, r *http.Request) {
	for _, vs := range r.Header {
		requests.WithLabelValues(vs[0]).Inc() // want `value comes from request header \(r\.Header\)$`
	}
}

func headerCommaOk(w http.ResponseWriter, r *http.Request) {
	if vs, ok := r.Header["X-Tenant"]; ok {
		requests.WithLabelValues(vs[0]).Inc() // want `value comes from request header \(r\.Header\["X-Tenant"\]\)$`
	}
}

// Error text is out of scope, and numbers and bytes do not carry the value.
func errorText(w http.ResponseWriter, r *http.Request) {
	err := fmt.Errorf("no route for %s", r.URL.Path)
	requests.WithLabelValues(err.Error()).Inc()
	requests.WithLabelValues(fmt.Sprintf("%v", err)).Inc()
}

func numbers(w http.ResponseWriter, r *http.Request) {
	n := len(r.URL.Path) + 1
	requests.WithLabelValues(fmt.Sprint(n)).Inc()
	requests.WithLabelValues(fmt.Sprint(r.URL.Path != "/")).Inc()
}

// Only the last iteration sets the raw value.
func setInLoop(w http.ResponseWriter, r *http.Request) {
	label := "a"
	for i := 0; i < 3; i++ {
		if i == 2 {
			label = r.Host
		}
	}
	requests.WithLabelValues(label).Inc() // want `value comes from request Host \(r\.Host\)$`
}
