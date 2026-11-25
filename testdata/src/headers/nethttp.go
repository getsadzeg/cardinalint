package headers

import (
	"net/http"
	"strconv"
)

// net/http: r.Header.Get / Values / index, r.UserAgent(), r.Referer().
func headerGet(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.Header.Get("X-Tenant")).Inc() // want "unbounded metric label"
}

func headerValues(w http.ResponseWriter, r *http.Request) {
	if vs := r.Header.Values("X-Client-Version"); len(vs) > 0 {
		requests.WithLabelValues(vs[0]).Inc() // want "unbounded metric label"
	}
}

func headerIndex(w http.ResponseWriter, r *http.Request) {
	if vs := r.Header["X-Client"]; len(vs) > 0 {
		requests.WithLabelValues(vs[0]).Inc() // want "unbounded metric label"
	}
}

func userAgent(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.UserAgent()).Inc() // want "unbounded metric label"
}

func referer(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.Referer()).Inc() // want "unbounded metric label"
}

func headerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		requests.WithLabelValues(r.Method).Inc()
		requests.WithLabelValues(r.Header.Get("X-Forwarded-Host")).Inc() // want "unbounded metric label"
	})
}

// The response header is written by this program.
func responseHeader(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	requests.WithLabelValues(w.Header().Get("Content-Type")).Inc()
}

func headerPresent(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(strconv.FormatBool(r.Header.Get("Authorization") != "")).Inc()
}
