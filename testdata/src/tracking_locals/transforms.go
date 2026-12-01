package tracking_locals

import (
	"bytes"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"strings"
)

// Library functions that keep the value, or write it somewhere.

func escapes(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(url.PathEscape(r.URL.Path)).Inc()    // want `value comes from request URL path \(r\.URL\.Path\)$`
	requests.WithLabelValues(url.QueryEscape(r.URL.Path)).Inc()   // want `value comes from request URL path \(r\.URL\.Path\)$`
	requests.WithLabelValues(html.EscapeString(r.URL.Path)).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	requests.WithLabelValues(path.Base(r.URL.Path)).Inc()         // want `value comes from request URL path \(r\.URL\.Path\)$`
	unescaped, _ := url.PathUnescape(r.URL.RawPath)
	requests.WithLabelValues(unescaped).Inc() // want `value comes from request URL path \(r\.URL\.RawPath\)$`
	query, _ := url.QueryUnescape(r.URL.RawPath)
	requests.WithLabelValues(query).Inc() // want `value comes from request URL path \(r\.URL\.RawPath\)$`
	joined, _ := url.JoinPath("https://example.com", r.URL.Path)
	requests.WithLabelValues(joined).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
}

func addresses(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(net.JoinHostPort(r.Host, "80")).Inc()            // want `value comes from request Host \(r\.Host\)$`
	requests.WithLabelValues(net.ParseIP(r.RemoteAddr).To4().String()).Inc()  // want `value comes from client address \(r\.RemoteAddr\)$`
	requests.WithLabelValues(net.ParseIP(r.RemoteAddr).To16().String()).Inc() // want `value comes from client address \(r\.RemoteAddr\)$`
	ap, _ := netip.ParseAddrPort(r.RemoteAddr)
	requests.WithLabelValues(ap.String()).Inc()                          // want `value comes from client address \(r\.RemoteAddr\)$`
	requests.WithLabelValues(ap.Addr().Unmap().String()).Inc()           // want `value comes from client address \(r\.RemoteAddr\)$`
	requests.WithLabelValues(netip.MustParseAddr(r.Host).String()).Inc() // want `value comes from request Host \(r\.Host\)$`
	addr, _ := netip.ParseAddr(r.Host)
	requests.WithLabelValues(addr.String()).Inc() // want `value comes from request Host \(r\.Host\)$`
}

func builders(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder
	b.WriteString("path:")
	b.WriteString(r.URL.Path)
	requests.WithLabelValues(b.String()).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`

	var written strings.Builder
	written.Write([]byte(r.Host))
	requests.WithLabelValues(written.String()).Inc() // want `value comes from request Host \(r\.Host\)$`

	var buf bytes.Buffer
	buf.WriteString(r.Host)
	requests.WithLabelValues(buf.String()).Inc() // want `value comes from request Host \(r\.Host\)$`

	var raw bytes.Buffer
	raw.Write([]byte(r.URL.Path))
	requests.WithLabelValues(raw.String()).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`

	var printed strings.Builder
	fmt.Fprint(&printed, r.Host)
	requests.WithLabelValues(printed.String()).Inc() // want `value comes from request Host \(r\.Host\)$`

	var formatted strings.Builder
	fmt.Fprintf(&formatted, "%s", r.URL.Path)
	requests.WithLabelValues(formatted.String()).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`

	var line bytes.Buffer
	fmt.Fprintln(&line, r.Host)
	requests.WithLabelValues(line.String()).Inc() // want `value comes from request Host \(r\.Host\)$`

	var fixed strings.Builder
	fixed.WriteString(r.Method)
	fmt.Fprintf(&fixed, "%d", len(r.URL.Path))
	requests.WithLabelValues(fixed.String()).Inc()
}
