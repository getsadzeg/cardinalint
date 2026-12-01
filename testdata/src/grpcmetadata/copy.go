package grpcmetadata

import (
	"context"

	"google.golang.org/grpc/metadata"
)

func copied(ctx context.Context) {
	md, _ := metadata.FromIncomingContext(ctx)
	if vs := md.Copy().Get("x-tenant"); len(vs) > 0 {
		calls.WithLabelValues(vs[0]).Inc() // want `value comes from incoming gRPC metadata \(md\.Copy\(\)\.Get\("x-tenant"\)\)$`
	}
	out, _ := metadata.FromOutgoingContext(ctx)
	if vs := out.Copy().Get("x-caller"); len(vs) > 0 {
		calls.WithLabelValues(vs[0]).Inc()
	}
}

func everyValue(ctx context.Context) {
	md, _ := metadata.FromIncomingContext(ctx)
	for _, vs := range md {
		calls.WithLabelValues(vs...).Inc() // want `value comes from incoming gRPC metadata \(md\)$`
	}
}
