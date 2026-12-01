// Package middleware is a minimized rewrite of grafana/dskit's cluster
// validation middleware (held-out rows HS21 and HS2). The cluster label the
// client sent comes from realbugs/dskit/clusterutil, a concrete call into
// another package, and is recorded exactly when it is not in the allowed
// list, so every distinct wrong value becomes a series. The route and
// method labels are left as parameters (unknown origin).
//
// Minimized: logging, soft-validation errors, excluded paths and user
// agents, and the health-check skip are left out.
//
// http sink: https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/middleware/http_cluster.go#L189
// grpc sink: https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/middleware/grpc_cluster.go#L135
package middleware

import (
	"errors"
	"net/http"

	"realbugs/dskit/clusterutil"

	"github.com/prometheus/client_golang/prometheus"
)

func ClusterValidationMiddleware(clusters []string, route string, invalidClusterRequests *prometheus.CounterVec) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := checkClusterFromRequest(r, clusters, route, invalidClusterRequests); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func checkClusterFromRequest(r *http.Request, expectedClusters []string, route string, invalidClusterRequests *prometheus.CounterVec) error {
	reqCluster, err := clusterutil.GetClusterFromRequest(r)
	if err == nil && clusterutil.IsClusterAllowed(reqCluster, expectedClusters) {
		return nil
	}

	if err == nil {
		// No error, but request's and server's cluster validation labels didn't match.
		expectedClusterForMetrics := expectedClusters[0]
		invalidClusterRequests.WithLabelValues("http", route, expectedClusterForMetrics, reqCluster).Inc() // want `value comes from request header \(req\.Header\.Values\(ClusterValidationLabelHeader\)\) via clusterutil\.GetClusterFromRequest$`
		return errors.New("rejected request with wrong cluster validation label")
	}

	if errors.Is(err, clusterutil.ErrNoClusterValidationLabelInHeader) {
		expectedClusterForMetrics := expectedClusters[0]
		invalidClusterRequests.WithLabelValues("http", route, expectedClusterForMetrics, "").Inc()
		return errors.New("rejected request with empty cluster validation label")
	}

	expectedClusterForMetrics := expectedClusters[0]
	invalidClusterRequests.WithLabelValues("http", route, expectedClusterForMetrics, "").Inc()
	return err
}
