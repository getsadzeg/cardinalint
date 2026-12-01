package suppression

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

type collector struct {
	once sync.Once
	vec  *prometheus.CounterVec //cardinalint:ignore covers the field only
	hook func(*http.Request)
}

func (c *collector) onceIgnored(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore covers the call of Do
	c.once.Do(func() {
		c.vec.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}) //cardinalint:ignore covers the call of Do
	c.vec.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func build(r0 *http.Request) *collector {
	return &collector{ //cardinalint:ignore covers the return only
		vec: requests,
		//cardinalint:ignore covers the return only
		hook: func(r *http.Request) {
			requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
		},
	}
}

func elseBranch(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		requests.WithLabelValues("x").Inc()
	} else { //cardinalint:ignore covers the header only
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
	if r.Method == "GET" {
		requests.WithLabelValues("x").Inc()
	} else {
		//cardinalint:ignore pinned by the load balancer
		requests.WithLabelValues(r.Host).Inc()
	}
}

func multiLineHeader(w http.ResponseWriter, r *http.Request) {
	if m := requests.WithLabelValues(
		r.Host,
	); m != nil && //cardinalint:ignore pinned by the load balancer
		r.Method == "GET" {
		m.Inc()
	}
	for i, m := 0, requests.WithLabelValues(r.Host); i < 2; i++ { //cardinalint:ignore pinned by the load balancer
		m.Inc()
	} //cardinalint:ignore covers the loop's header
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func typeSwitch(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore pinned by the load balancer
	switch any(requests.WithLabelValues(r.Host)).(type) {
	case prometheus.Counter:
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
		//cardinalint:ignore nothing but the next clause follows
	case fmt.Stringer:
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

func multiLineCase(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET",
		requests.WithLabelValues(r.Host) != nil: //cardinalint:ignore pinned by the load balancer
		requests.WithLabelValues("x").Inc()
	case r.Method == "PUT",
		requests.WithLabelValues(r.Host) != nil: // want `value comes from request Host \(r\.Host\)$`
		//cardinalint:ignore pinned by the load balancer
		requests.WithLabelValues(r.Host).Inc()
	}
}

func received(w http.ResponseWriter, r *http.Request, chans map[prometheus.Counter]chan int) {
	select {
	//cardinalint:ignore pinned by the load balancer
	case <-chans[requests.WithLabelValues(r.Host)]:
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	case <-chans[requests.WithLabelValues(r.Host)]: // want `value comes from request Host \(r\.Host\)$`
	}
}

func nested(w http.ResponseWriter, r *http.Request) {
	go func() {
		defer func() {
			requests.WithLabelValues(r.Host).Inc() //cardinalint:ignore pinned by the load balancer
			requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
		}() //cardinalint:ignore covers the defer only
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}()
}

func assigned(w http.ResponseWriter, r *http.Request) {
	a, b := requests.WithLabelValues(r.Host), //cardinalint:ignore covers the whole assignment
		requests.WithLabelValues(r.URL.Path)
	a.Inc()
	b.Inc()
	//cardinalint:ignore covers the bare block's comment only

	{
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
	//cardinalint:ignore a block has no calls of its own
	{
		requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

func sameLineTwice(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore covers both calls of the statement
	requests.WithLabelValues(r.Host).Add(float64(len(fmt.Sprint(requests.WithLabelValues(r.URL.Path)))))
}

func rangeFunc(w http.ResponseWriter, r *http.Request) {
	//cardinalint:ignore covers the header only
	for s := range func(yield func(string) bool) { yield(r.Host) } {
		requests.WithLabelValues(s).Inc() // want `value comes from request Host \(r\.Host\)$`
		//cardinalint:ignore pinned by the load balancer
		requests.WithLabelValues(r.Host).Inc()
	}
}

// helper records in its own statement, whatever covers the caller's.
func helper(host string) {
	requests.WithLabelValues(host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func callsHelper(w http.ResponseWriter, r *http.Request) {
	helper(r.Host) //cardinalint:ignore covers the call only
}

func immediately(w http.ResponseWriter, r *http.Request) {
	func(m prometheus.Counter) {
		m.Inc()
	}(requests.WithLabelValues(r.Host)) //cardinalint:ignore pinned by the load balancer
}

const (
	//cardinalint:ignore covers the constant only
	limit = 1
)

func afterConst(w http.ResponseWriter, r *http.Request) {
	const local = 1                        //cardinalint:ignore covers the constant only
	requests.WithLabelValues(r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}
