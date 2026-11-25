package cardinalint

import (
	"fmt"
	"strings"
)

// funcFact summarizes a function or method for the packages that call it.
// Parameter indices count the receiver of a method as parameter 0.
type funcFact struct {
	// Results describes how each result may carry client-controlled data.
	Results []resultFact
	// SinkParams are the parameters whose values reach a metric label.
	SinkParams []int
	// Stores describes what the function stores through its parameters
	// (into the map, slice or struct a parameter points to).
	Stores []storeFact
}

// storeFact is what a function may store through parameter Param. Its
// request fields are unused.
type storeFact struct {
	Param int
	Value resultFact
}

type resultFact struct {
	Sources []factSource // client-controlled data the result may hold
	Params  []int        // parameters whose values the result may hold

	// When the result is a request object (a request, its URL or
	// header, a framework context): whether it may be incoming, may be
	// outgoing, and which request parameters it is derived from.
	ReqIn, ReqOut bool
	ReqParams     []int
}

// factSource is a source a result may hold, unconditionally (Param < 0)
// or when parameter Param is an incoming request object.
type factSource struct {
	Desc  string
	Expr  string
	Param int
}

func (*funcFact) AFact() {}

func (f *funcFact) String() string {
	var parts []string
	for i, r := range f.Results {
		for _, s := range r.Sources {
			if s.Param < 0 {
				parts = append(parts, fmt.Sprintf("result %d: %s (%s)", i, s.Desc, s.Expr))
			} else {
				parts = append(parts, fmt.Sprintf("result %d: %s (%s) if param %d is incoming", i, s.Desc, s.Expr, s.Param))
			}
		}
		for _, p := range r.Params {
			parts = append(parts, fmt.Sprintf("result %d: param %d", i, p))
		}
		if r.ReqIn {
			parts = append(parts, fmt.Sprintf("result %d: incoming request", i))
		}
		if r.ReqOut {
			parts = append(parts, fmt.Sprintf("result %d: outgoing request", i))
		}
		for _, p := range r.ReqParams {
			parts = append(parts, fmt.Sprintf("result %d: request from param %d", i, p))
		}
	}
	for _, p := range f.SinkParams {
		parts = append(parts, fmt.Sprintf("param %d: label", p))
	}
	for _, st := range f.Stores {
		for _, s := range st.Value.Sources {
			parts = append(parts, fmt.Sprintf("stores into param %d: %s (%s)", st.Param, s.Desc, s.Expr))
		}
		for _, p := range st.Value.Params {
			parts = append(parts, fmt.Sprintf("stores into param %d: param %d", st.Param, p))
		}
	}
	return "cardinalint(" + strings.Join(parts, "; ") + ")"
}

func (f *funcFact) empty() bool {
	if len(f.SinkParams) > 0 || len(f.Stores) > 0 {
		return false
	}
	for _, r := range f.Results {
		if len(r.Sources) > 0 || len(r.Params) > 0 || r.ReqIn || r.ReqOut || len(r.ReqParams) > 0 {
			return false
		}
	}
	return true
}
