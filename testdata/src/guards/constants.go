package guards

import "net/http"

// Comparisons with constants written the other way round, negated, or with a
// converted value.

type route string

func constantFirst(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if "/login" == p {
		requests.WithLabelValues(p).Inc()
	}
	if "/login" != p {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

func negated(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if !(p != "/login") {
		requests.WithLabelValues(p).Inc()
	}
	if !(p == "/login") {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

func convertedValue(w http.ResponseWriter, r *http.Request) {
	p := []byte(r.URL.Path)
	if string(p) == "/login" {
		requests.WithLabelValues(string(p)).Inc()
	}
	q := r.URL.RawPath
	if route(q) == "/login" {
		requests.WithLabelValues(q).Inc()
	}
}

func concatenated(w http.ResponseWriter, r *http.Request) {
	a, b := r.Host, r.URL.Path
	if a+b == "example.com/login" {
		requests.WithLabelValues(a + b).Inc()
		requests.WithLabelValues(a).Inc()
		requests.WithLabelValues(b).Inc()
	}
}

// Equal to another client value: not bounded.
func equalToClient(w http.ResponseWriter, r *http.Request) {
	p, q := r.URL.Path, r.URL.RawPath
	if p == q {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// A number made from the value says nothing about the value.
func firstByte(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if p[0] == '/' {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// Checked on one of two paths only.
func onePath(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if r.Method == "GET" {
		if p != "/login" {
			return
		}
	}
	requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

// The check is after the sink, and the value is new in each iteration.
func staleCheck(w http.ResponseWriter, r *http.Request) {
	for _, p := range r.Header["X-Path"] {
		requests.WithLabelValues(p).Inc() // want `value comes from request header \(r\.Header\["X-Path"\]\)$`
		if p != "/login" {
			return
		}
	}
}

// The negation of a check kept in a variable.
func negatedVariable(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	other := p != "/login"
	login := !other
	if login {
		requests.WithLabelValues(p).Inc()
	} else {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// The value is a parameter.
func recordParameter(p string) {
	if p == "/login" {
		requests.WithLabelValues(p).Inc()
	}
	if p != "/logout" {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
	requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func parameter(w http.ResponseWriter, r *http.Request) { recordParameter(r.URL.Path) }
