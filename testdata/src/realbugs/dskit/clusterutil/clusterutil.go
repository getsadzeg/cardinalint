// Package clusterutil is a minimized rewrite of grafana/dskit clusterutil:
// it reads the cluster validation label the client sent, from an HTTP
// header or from incoming gRPC metadata, and returns it to the middleware
// package (realbugs/dskit/middleware), which records it as a label.
//
// http origin: https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/clusterutil/clusterutil.go#L71
// grpc origin: https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/clusterutil/clusterutil.go#L44
package clusterutil

import (
	"context"
	"errors"
	"net/http"

	"google.golang.org/grpc/metadata"
)

const (
	ClusterValidationLabelHeader      = "X-Cluster"
	MetadataClusterValidationLabelKey = "x-cluster"
)

var (
	ErrNoClusterValidationLabel         = errors.New("no cluster validation label in context")
	ErrNoClusterValidationLabelInHeader = errors.New("no cluster validation label in request header")
	errDifferentClusterValidationLabels = errors.New("different cluster validation labels")
)

// GetClusterFromIncomingContext returns a single metadata value
// corresponding to the MetadataClusterValidationLabelKey key from the
// incoming context, if it exists.
func GetClusterFromIncomingContext(ctx context.Context) (string, error) {
	clusterIDs := metadata.ValueFromIncomingContext(ctx, MetadataClusterValidationLabelKey)
	if len(clusterIDs) > 1 {
		return "", errDifferentClusterValidationLabels
	}
	if len(clusterIDs) == 0 || clusterIDs[0] == "" {
		return "", ErrNoClusterValidationLabel
	}
	return clusterIDs[0], nil
}

// GetClusterFromRequest returns a single value corresponding to the
// ClusterValidationLabelHeader key from the header of the given request,
// if it exists.
func GetClusterFromRequest(req *http.Request) (string, error) {
	clusterIDs := req.Header.Values(ClusterValidationLabelHeader)
	if len(clusterIDs) > 1 {
		return "", errDifferentClusterValidationLabels
	}
	if len(clusterIDs) == 0 || clusterIDs[0] == "" {
		return "", ErrNoClusterValidationLabelInHeader
	}
	return clusterIDs[0], nil
}

// IsClusterAllowed checks if the provided cluster is in the list of
// allowed clusters.
func IsClusterAllowed(cluster string, allowedClusters []string) bool {
	for _, allowed := range allowedClusters {
		if cluster == allowed {
			return true
		}
	}
	return false
}
