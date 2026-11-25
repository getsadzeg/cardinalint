package cardinalint

const grpcMetadata = "google.golang.org/grpc/metadata"

// grpcMetadataModel describes gRPC metadata: the incoming metadata of a
// server call is set by the client (the gRPC form of request headers).
// Metadata the program builds or sends (New, Pairs, FromOutgoingContext)
// is not a source.
var grpcMetadataModel = model{
	containerSources: []sourceRule{
		{m: typeName(grpcMetadata, "MD"), desc: "incoming gRPC metadata"},
	},
	requests: []requestRule{
		{m: fn(grpcMetadata, "FromIncomingContext"), base: noBase},
		{m: method(grpcMetadata, "MD", "Copy"), base: 0},
		{m: fn(grpcMetadata, "FromOutgoingContext"), base: noBase, outgoing: true},
	},
	sources: []sourceRule{
		{m: fn(grpcMetadata, "ValueFromIncomingContext"), desc: "incoming gRPC metadata", base: noBase},
		{m: method(grpcMetadata, "MD", "Get"), desc: "incoming gRPC metadata", base: 0},
	},
}
