// Package grpcmetadata covers gRPC incoming metadata, the gRPC form of
// request headers: values read through metadata.FromIncomingContext or
// metadata.ValueFromIncomingContext are set by the client and unbounded.
// Outgoing metadata is set by this program and is not a source. gRPC method
// names are out of scope.
package grpcmetadata

import (
	"context"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc/metadata"
)

var calls = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "grpc_calls_total"}, []string{"label"})

func incomingGet(ctx context.Context) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return
	}
	if vs := md.Get("x-tenant"); len(vs) > 0 {
		calls.WithLabelValues(vs[0]).Inc() // want `value comes from incoming gRPC metadata \(md\.Get\("x-tenant"\)\)$`
	}
}

func incomingIndex(ctx context.Context) {
	md, _ := metadata.FromIncomingContext(ctx)
	if vs := md["user-agent"]; len(vs) > 0 {
		calls.WithLabelValues(vs[0]).Inc() // want `value comes from incoming gRPC metadata \(md\["user-agent"\]\)$`
	}
}

func incomingValue(ctx context.Context) {
	if vs := metadata.ValueFromIncomingContext(ctx, "x-client"); len(vs) > 0 {
		calls.WithLabelValues(vs[0]).Inc() // want `value comes from incoming gRPC metadata \(metadata\.ValueFromIncomingContext\(ctx, "x-client"\)\)$`
	}
}

func outgoing(ctx context.Context) {
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-caller", "billing"))
	md, _ := metadata.FromOutgoingContext(ctx)
	if vs := md.Get("x-caller"); len(vs) > 0 {
		calls.WithLabelValues(vs[0]).Inc()
	}
}

func incomingPresent(ctx context.Context) {
	md, _ := metadata.FromIncomingContext(ctx)
	calls.WithLabelValues(strconv.FormatBool(len(md.Get("authorization")) > 0)).Inc()
}
