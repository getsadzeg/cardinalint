// Package gofr is a minimized rewrite of gofr's HTTP metrics middleware
// before its cardinality fixes: the label starts as the gorilla/mux route
// template, but static-file extensions, "/" and "/static" fall back to the raw
// r.URL.Path. The sink is a method on a package-local metrics interface, so
// it is reported only with -sinks=realbugs/gofr.metrics.RecordHistogram:3.
//
// origin + sink: https://github.com/gofr-dev/gofr/blob/8af7695df3c7109dd1b817fce745e7ae6d7b9dfb/pkg/gofr/http/middleware/metrics.go#L29-L53
package gofr

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

type metrics interface {
	IncrementCounter(ctx context.Context, name string, labels ...string)
	RecordHistogram(ctx context.Context, name string, value float64, labels ...string)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func Metrics(m metrics) func(inner http.Handler) http.Handler {
	return func(inner http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			srw := &statusWriter{ResponseWriter: w}

			path, _ := mux.CurrentRoute(r).GetPathTemplate()

			switch strings.ToLower(filepath.Ext(r.URL.Path)) {
			case ".css", ".js", ".png", ".ico", ".svg", ".html", ".json":
				path = r.URL.Path
			}

			if path == "/" || strings.HasPrefix(path, "/static") {
				path = r.URL.Path
			}

			path = strings.TrimSuffix(path, "/")

			defer func(res *statusWriter, req *http.Request) {
				if path == "/graphql" {
					return
				}
				m.RecordHistogram(context.Background(), "app_http_response", time.Since(start).Seconds(), "path", path, "method", req.Method, "status", fmt.Sprintf("%d", res.status)) // want `value comes from request URL path \(r\.URL\.Path\)$`
			}(srw, r)

			inner.ServeHTTP(srw, r)
		})
	}
}
