// Package outgoing covers client-side requests. Their URL and Host are
// chosen by this program, not by a remote client, so they are not sources.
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
