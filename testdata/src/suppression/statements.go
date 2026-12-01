package suppression

import (
	"errors"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

// A comment inside a statement covers it.

func insideCall(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(
		r.Host, //cardinalint:ignore pinned by the load balancer
	).Inc()
}

func insideCallOwnLine(w http.ResponseWriter, r *http.Request) {
	requests.With(prometheus.Labels{
		//cardinalint:ignore pinned by the load balancer
		"path": r.Host,
	}).Inc()
}

func firstLine(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues( //cardinalint:ignore pinned by the load balancer
		r.Host,
	).Inc()
}

func lastLine(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(
		r.Host,
	).Inc() //cardinalint:ignore pinned by the load balancer
}

func aboveMultiLine(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore pinned by the load balancer
	requests.
		WithLabelValues(
			r.Host).
		Inc()
}

func chained(w http.ResponseWriter, r *http.Request) {
	requests.
		//cardinalint:ignore pinned by the load balancer
		WithLabelValues(r.Host).
		Inc()
}

func longReason(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore pinned by the load balancer,
	// see its configuration
	requests.WithLabelValues(r.Host).Inc()
}

func several(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore pinned by the load balancer
	//cardinalint:ignore and only used internally
	requests.WithLabelValues(
		r.Host, //cardinalint:ignore once more
	).Inc()
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func oneWithoutReason(w http.ResponseWriter, r *http.Request) {
	// want +1 "cardinalint:ignore needs a reason"
	//cardinalint:ignore
	//cardinalint:ignore pinned by the load balancer
	requests.WithLabelValues(r.Host).Inc()
}

// A trailing comment does not cover the next line.

func trailing(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues("x").Inc()    //cardinalint:ignore this one only
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func trailingMultiLine(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(
		"x",
	).Inc() //cardinalint:ignore this one only
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func openingBrace(w http.ResponseWriter, r *http.Request) { //cardinalint:ignore covers no statement
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	{                                      //cardinalint:ignore covers no statement
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	} //cardinalint:ignore covers no statement
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// Nothing is right below the last comment of a block.

func lastInBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		requests.WithLabelValues("x").Inc()
		//cardinalint:ignore covers no statement
	} else if m, err := requests.GetMetricWithLabelValues(r.Host); err == nil { // want `value comes from request Host \(r\.Host\)$`
		m.Inc()
	}
	use(requests.WithLabelValues(r.Host), func() { // want `value comes from request Host \(r\.Host\)$`
		//cardinalint:ignore covers no statement
	})
	//cardinalint:ignore covers no statement
}

// A comment on a function covers no statement.
//
//cardinalint:ignore covers no statement
func documented(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// Bodies need their own comment; headers are covered.

func ifHeader(w http.ResponseWriter, r *http.Request) {
	if m, err := requests.GetMetricWithLabelValues(r.Host); err == nil { //cardinalint:ignore pinned by the load balancer
		m.Inc()
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
	//cardinalint:ignore pinned by the load balancer
	if m, err := requests.GetMetricWithLabelValues(r.Host); err == nil {
		m.Inc()
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	} else if m, err := requests.GetMetricWithLabelValues(r.Host); err == nil { // want `value comes from request Host \(r\.Host\)$`
		m.Inc()
	} else {
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
	if r.Method == "GET" {
	} else if m, err := requests.GetMetricWithLabelValues(r.Host); err == nil { //cardinalint:ignore pinned by the load balancer
		m.Inc()
	}
}

func loops(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore pinned by the load balancer
	for m := requests.WithLabelValues(r.Host); m != nil; m = requests.WithLabelValues(r.Host) {
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
	//cardinalint:ignore pinned by the load balancer
	for range []prometheus.Counter{requests.WithLabelValues(r.Host)} {
		//cardinalint:ignore pinned by the load balancer
		requests.WithLabelValues(r.Host).Inc()
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

func labeled(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore pinned by the load balancer
loop:
	for m := requests.WithLabelValues(r.Host); m != nil; {
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
		break loop
	}
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func switches(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore pinned by the load balancer
	switch m := requests.WithLabelValues(r.Host); {
	case m != nil: //cardinalint:ignore this clause's expressions only
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	//cardinalint:ignore pinned by the load balancer
	case requests.WithLabelValues(r.Host) != nil:
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	case requests.WithLabelValues(r.Host) != nil: // want `value comes from request Host \(r\.Host\)$`
		//cardinalint:ignore pinned by the load balancer
		requests.WithLabelValues(r.Host).Inc()
		requests.WithLabelValues("x").Inc() //cardinalint:ignore this one only
	default:
		requests.WithLabelValues(r.Host).Inc() //cardinalint:ignore pinned by the load balancer
	}
}

func selects(w http.ResponseWriter, r *http.Request, ch chan prometheus.Counter) {
	//cardinalint:ignore covers no expression
	select {
	case ch <- requests.WithLabelValues(r.Host): // want `value comes from request Host \(r\.Host\)$`
	case ch <- requests.WithLabelValues(r.Host): //cardinalint:ignore pinned by the load balancer
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

func closures(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore covers the defer only
	defer func() {
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}()
	go func() { //cardinalint:ignore covers the go only
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}() //cardinalint:ignore covers the go only
	//cardinalint:ignore covers the defer
	defer requests.WithLabelValues(r.Host).Inc()
	defer func() {
		//cardinalint:ignore pinned by the load balancer
		requests.WithLabelValues(r.Host).Inc()
	}()
	//cardinalint:ignore covers both calls, not the function between them
	use(requests.WithLabelValues(r.Host), func() {
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}, requests.WithLabelValues(r.Host))
	//cardinalint:ignore covers the assignment only
	_ = []struct {
		f func()
		c prometheus.Counter
	}{{
		f: func() {
			requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
		},
		c: requests.WithLabelValues(r.Host),
	}}
}

func use(...any) {}

func declared(w http.ResponseWriter, r *http.Request) error {
	//cardinalint:ignore pinned by the load balancer
	var a = requests.WithLabelValues(r.Host)
	//cardinalint:ignore covers no variable
	var (
		b = requests.WithLabelValues(r.Host) //cardinalint:ignore pinned by the load balancer
		c = requests.WithLabelValues(r.Host) // want `value comes from request Host \(r\.Host\)$`
		//cardinalint:ignore pinned by the load balancer
		d = requests.WithLabelValues(r.Host)
	)
	use(a, b, c, d)
	//cardinalint:ignore pinned by the load balancer
	return errors.Join(nil, recordErr(requests.WithLabelValues(r.Host)))
}

func recordErr(prometheus.Counter) error { return nil }

// Package-level variables.

//cardinalint:ignore pinned by the load balancer
var single = requests.WithLabelValues(currentHost)

var notCovered = requests.WithLabelValues(currentHost) // want `value comes from request Host \(r\.Host\)$`

//cardinalint:ignore covers no variable
var (
	grouped  = requests.WithLabelValues(currentHost) //cardinalint:ignore pinned by the load balancer
	grouped2 = requests.WithLabelValues(currentHost) // want `value comes from request Host \(r\.Host\)$`
)

//cardinalint:ignore covers the variable, not the function's body
var handler = func(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

var currentHost string

func setHost(w http.ResponseWriter, r *http.Request) { currentHost = r.Host }
