package testfiles

import "net/http"

func testHandler(w http.ResponseWriter, r *http.Request) {
	record(r.URL.Path)
	current = r.Host
	label = func(r *http.Request) string { return r.Host }
	//cardinalint:ignore
	requests.WithLabelValues(r.URL.Path).Inc()
}

var _ = func(w http.ResponseWriter, r *http.Request) bool {
	current = r.URL.Path
	record(r.Host)
	requests.WithLabelValues(r.Host).Inc()
	return true
}

func callHandler() {
	r, _ := http.NewRequest("GET", "/", nil)
	testedHandler(r)
}

var _ any = testedHandler
