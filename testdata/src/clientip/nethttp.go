package clientip

import (
	"net"
	"net/http"
	"strconv"
)

// net/http: r.RemoteAddr, with or without the port.
func remoteAddr(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(r.RemoteAddr).Inc() // want `value comes from client address \(r\.RemoteAddr\)$`
}

func remoteHost(w http.ResponseWriter, r *http.Request) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = "unknown"
	}
	requests.WithLabelValues(host).Inc() // want `value comes from client address \(r\.RemoteAddr\)$`
}

func remoteAddrMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		requests.WithLabelValues(r.RemoteAddr).Inc() // want `value comes from client address \(r\.RemoteAddr\)$`
	})
}

func remotePrivate(w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	private := false
	if ip := net.ParseIP(host); ip != nil {
		private = ip.IsPrivate()
	}
	requests.WithLabelValues(strconv.FormatBool(private)).Inc()
}
