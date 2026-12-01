package middleware

import (
	"context"
	"errors"

	"realbugs/dskit/clusterutil"

	"github.com/prometheus/client_golang/prometheus"
)

// checkClusterFromIncomingContext is the gRPC twin of
// checkClusterFromRequest; method is the gRPC full method name (out of
// scope, left as a parameter).
func checkClusterFromIncomingContext(ctx context.Context, method string, expectedClusters []string, invalidClusterRequests *prometheus.CounterVec) error {
	reqCluster, err := clusterutil.GetClusterFromIncomingContext(ctx)
	if err == nil && clusterutil.IsClusterAllowed(reqCluster, expectedClusters) {
		return nil
	}

	if err == nil {
		expectedClusterForMetrics := expectedClusters[0]
		invalidClusterRequests.WithLabelValues("grpc", method, expectedClusterForMetrics, reqCluster).Inc() // want `value comes from incoming gRPC metadata \(metadata\.ValueFromIncomingContext\(ctx, MetadataClusterValidationLabelKey\)\) via clusterutil\.GetClusterFromIncomingContext$`
		return errors.New("rejected request with wrong cluster validation label")
	}

	if errors.Is(err, clusterutil.ErrNoClusterValidationLabel) {
		expectedClusterForMetrics := expectedClusters[0]
		invalidClusterRequests.WithLabelValues("grpc", method, expectedClusterForMetrics, "").Inc()
		return errors.New("rejected request with empty cluster validation label")
	}

	expectedClusterForMetrics := expectedClusters[0]
	invalidClusterRequests.WithLabelValues("grpc", method, expectedClusterForMetrics, "").Inc()
	return err
}

var _ = checkClusterFromIncomingContext
