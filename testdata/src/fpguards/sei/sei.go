// Package sei is a minimized rewrite of sei-chain's RPC method bucketing:
// the request's method name is checked against package-level allowlist map
// literals that are never written, and anything unknown collapses to the
// constant "other". Upstream the method comes from the JSON-RPC body; here
// it is the CometBFT URI-style GET path (/status, /block), so v1 sources
// apply. Must not be reported.
//
// normalizer: https://github.com/sei-protocol/sei-chain/blob/7f73ff2578ecb2268d7b0bc0e57aa86ad76b6d50/ratelimiter/method_bucket.go#L81
// sink:       https://github.com/sei-protocol/sei-chain/blob/7f73ff2578ecb2268d7b0bc0e57aa86ad76b6d50/ratelimiter/registry.go#L114
package sei

import (
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const (
	planeCometBFT        = "cometbft"
	rpcMethodBucketOther = "other"
	maxRPCMethodLen      = 128
)

var knownRPCNamespaces = map[string]struct{}{
	"eth":    {},
	"net":    {},
	"sei":    {},
	"debug":  {},
	"txpool": {},
	"web3":   {},
}

var knownCometBFTRPCMethods = map[string]struct{}{
	"abci_info": {},
	"block":     {},
	"health":    {},
	"status":    {},
	"tx":        {},
}

func bucketRPCMethod(plane, method string) string {
	if plane == planeCometBFT {
		return bucketCometBFTRPCMethod(method)
	}
	return bucketNamespacedRPCMethod(method)
}

func bucketCometBFTRPCMethod(method string) string {
	if method == "" || len(method) > maxRPCMethodLen {
		return rpcMethodBucketOther
	}
	if _, ok := knownCometBFTRPCMethods[method]; ok {
		return method
	}
	return rpcMethodBucketOther
}

func bucketNamespacedRPCMethod(method string) string {
	if method == "" || len(method) > maxRPCMethodLen {
		return rpcMethodBucketOther
	}
	underscore := strings.IndexByte(method, '_')
	if underscore <= 0 {
		return rpcMethodBucketOther
	}
	ns := method[:underscore]
	if _, ok := knownRPCNamespaces[ns]; !ok {
		return rpcMethodBucketOther
	}
	return ns
}

type limiter struct {
	rejected metric.Int64Counter
	plane    string
}

func (l *limiter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	method := strings.TrimPrefix(r.URL.Path, "/")
	l.rejected.Add(r.Context(), 1, metric.WithAttributes(attribute.String("method_namespace", bucketRPCMethod(l.plane, method))))
}
