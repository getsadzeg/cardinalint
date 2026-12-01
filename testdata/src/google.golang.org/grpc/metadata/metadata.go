// Package metadata is a minimal stub of google.golang.org/grpc/metadata for
// analysistest. Signatures follow grpc-go v1.77.0 (metadata/metadata.go).
package metadata

import "context"

// MD is a mapping from metadata keys to values.
type MD map[string][]string

// New creates an MD from a given key-value map.
func New(m map[string]string) MD { return nil }

// Pairs returns an MD formed by the mapping of key, value ...
func Pairs(kv ...string) MD { return nil }

// Get obtains the values for a given key.
func (md MD) Get(k string) []string { return md[k] }

// FromIncomingContext returns the incoming metadata in ctx if it exists.
func FromIncomingContext(ctx context.Context) (MD, bool) { return nil, false }

// ValueFromIncomingContext returns the metadata value corresponding to the
// metadata key from the incoming metadata if it exists.
func ValueFromIncomingContext(ctx context.Context, key string) []string { return nil }

// FromOutgoingContext returns the outgoing metadata in ctx if it exists.
func FromOutgoingContext(ctx context.Context) (MD, bool) { return nil, false }

// NewOutgoingContext creates a new context with outgoing md attached.
func NewOutgoingContext(ctx context.Context, md MD) context.Context { return ctx }

// Copy returns a copy of md.
func (md MD) Copy() MD { return md }
