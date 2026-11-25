// Package reqinfo holds source-side helpers that crosspkg/caller calls
// across the package boundary: concrete functions and methods that return a
// request header (a source) and ones that return a constant or a value
// normalized to constants (bounded). It has no sinks.
package reqinfo

import (
	"errors"
	"net/http"
)

// Tenant returns a request header.
func Tenant(r *http.Request) string { return r.Header.Get("X-Tenant") }

// TenantOrDefault reaches the header through an in-package call.
func TenantOrDefault(r *http.Request) string {
	if t := Tenant(r); t != "" {
		return t
	}
	return "default"
}

var errNoTeam = errors.New("no team header")

// Team returns the header as the first of two results.
func Team(r *http.Request) (string, error) {
	vs := r.Header.Values("X-Team")
	if len(vs) == 0 || vs[0] == "" {
		return "", errNoTeam
	}
	return vs[0], nil
}

// Region returns a constant.
func Region(r *http.Request) string { return "eu-west-1" }

// Kind normalizes a header to constants.
func Kind(r *http.Request) string {
	switch r.Header.Get("X-Kind") {
	case "batch":
		return "batch"
	default:
		return "online"
	}
}

// Extractor reads a configured header (a concrete method).
type Extractor struct{ Header string }

func (e *Extractor) Value(r *http.Request) string { return r.Header.Get(e.Header) }

// Source is an interface; calls through it are not followed.
type Source interface {
	Value(r *http.Request) string
}

func NewSource(header string) Source { return &Extractor{Header: header} }
