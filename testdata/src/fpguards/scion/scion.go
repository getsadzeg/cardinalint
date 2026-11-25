// Package scion is a minimized rewrite of scion's peerToLabel: a switch that
// maps the peer to one of three constants. Upstream the peer is a gRPC peer
// ISD-AS; here it is the request Host, so v1 sources apply. Must not be
// reported.
//
// normalizer: https://github.com/scionproto/scion/blob/79114546b840eb451120d33d4a53ffd786227ff3/control/segreg/grpc/registration_server.go#L200
// sink:       https://github.com/scionproto/scion/blob/79114546b840eb451120d33d4a53ffd786227ff3/control/segreg/grpc/registration_server.go#L146
package scion

import (
	"net/http"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

type requestLabels struct {
	Src    string
	Result string
}

func (l requestLabels) Expand() []string { return []string{l.Src, l.Result} }

func (l requestLabels) WithResult(result string) requestLabels {
	l.Result = result
	return l
}

func peerToLabel(peer, local string) string {
	switch {
	case peer == local:
		return "as_local"
	case strings.HasSuffix(peer, "."+local):
		return "isd_local"
	default:
		return "isd_remote"
	}
}

type registrationServer struct {
	localHost     string
	registrations *prometheus.CounterVec
}

func (s *registrationServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	labels := requestLabels{Src: peerToLabel(r.Host, s.localHost)}
	s.registrations.WithLabelValues(labels.WithResult("ok_new").Expand()...).Inc()
}
