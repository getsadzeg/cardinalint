// Package tracking_fields covers flow through struct fields: within one
// function, through a struct passed to a helper, and through a field written
// in one method and read in another.
package tracking_fields

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total"}, []string{"label"})

type info struct {
	route  string
	host   string
	method string
}

func sameFunction(w http.ResponseWriter, r *http.Request) {
	i := info{route: r.Pattern, host: r.Host}
	requests.WithLabelValues(i.route).Inc()
	requests.WithLabelValues(i.host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func recordInfo(i *info) {
	requests.WithLabelValues(i.host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func viaHelper(w http.ResponseWriter, r *http.Request) {
	i := &info{method: r.Method}
	i.host = r.Host
	recordInfo(i)
}

// Field written in one method and read in another.
type tracker struct {
	lastPath   string
	lastMethod string
}

func (t *tracker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	t.lastPath = r.URL.Path
	t.lastMethod = r.Method
}

func (t *tracker) flush() {
	requests.WithLabelValues(t.lastPath).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	requests.WithLabelValues(t.lastMethod).Inc()
}

// A field only ever assigned configuration values stays quiet.
type config struct{ service string }

type server struct{ cfg config }

func newServer(name string) *server { return &server{cfg: config{service: name}} }

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(s.cfg.service).Inc()
}

var _ = newServer("api")
