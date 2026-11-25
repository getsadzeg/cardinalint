// Package outgoing covers client-side requests. Their URL, Host, headers
// and RemoteAddr are chosen by this program, not by a remote client, so they
// are not sources.
package outgoing

import (
	"context"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var calls = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "client_requests_total"}, []string{"host", "path"})

func newRequest(ctx context.Context, client *http.Client) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/v1/items", nil)
	if err != nil {
		return err
	}
	calls.WithLabelValues(req.Host, req.URL.Path).Inc()
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	calls.WithLabelValues(resp.Request.URL.Host, resp.Request.URL.Path).Inc()
	return nil
}

func plainNewRequest() {
	req, _ := http.NewRequest(http.MethodPost, "https://api.example.com/v1/orders", nil)
	calls.WithLabelValues(req.URL.Host, req.URL.String()).Inc()
}

// RoundTripper middleware: the request argument is outgoing.
type instrumentedTransport struct{ next http.RoundTripper }

func (t *instrumentedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	calls.WithLabelValues(req.Host, req.URL.Path).Inc()
	return t.next.RoundTrip(req)
}

var _ http.RoundTripper = (*instrumentedTransport)(nil)

// RoundTripperFunc-style adapter.
type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func instrument(next http.RoundTripper) http.RoundTripper {
	return roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		calls.WithLabelValues(req.URL.Host, req.URL.Path).Inc()
		return next.RoundTrip(req)
	})
}

// http.Client.Get / Head take a URL string chosen by the program.
func get(client *http.Client, url string) {
	resp, err := client.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	calls.WithLabelValues(resp.Request.Host, resp.Request.URL.Path).Inc()
}

// Headers, User-Agent and RemoteAddr of an outgoing request are set by this
// program; response headers come from the called server, not from a client
// of this one.
func outgoingHeaders(client *http.Client) {
	req, _ := http.NewRequest(http.MethodGet, "https://api.example.com/v1/items", nil)
	req.Header.Set("X-Caller", "billing")
	calls.WithLabelValues(req.Header.Get("X-Caller"), req.UserAgent()).Inc()
	calls.WithLabelValues(req.RemoteAddr, req.Referer()).Inc()
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	calls.WithLabelValues(resp.Header.Get("Server"), resp.Request.Header.Get("X-Caller")).Inc()
}

type headerTransport struct{ next http.RoundTripper }

func (t *headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	calls.WithLabelValues(req.Header.Get("X-Caller"), req.RemoteAddr).Inc()
	return t.next.RoundTrip(req)
}

var _ http.RoundTripper = (*headerTransport)(nil)
