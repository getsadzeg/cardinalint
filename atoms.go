package cardinalint

import (
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ssa"
)

type source struct {
	desc string
	expr string
	via  string // the function of another package it came through, if any
	pos  token.Pos
	// guard, when set, bounds the source on the paths of fn (the
	// function that reads it) that rule its condition out.
	guard *statusGuard
	fn    *ssa.Function
}

func (s *source) String() string {
	out := s.desc
	if s.expr != "" {
		out += " (" + s.expr + ")"
	}
	if s.via != "" {
		out += " via " + s.via
	}
	return out
}

type atomKind uint8

const (
	atomSource atomKind = iota
	// atomCondSource is client-controlled data if parameter idx of fn is
	// an incoming request object.
	atomCondSource
	atomParam
	atomFreeVar
	// atomField is whatever is stored in a struct field, in any instance
	// (field-based).
	atomField
	atomGlobal
	// atomCell is whatever another function stores into a local variable
	// captured by a closure.
	atomCell
)

// An atom is one possible origin of a value. Values are described by sets
// of atoms. Source atoms are client-controlled; the other kinds are nodes
// of the package flow graph, resolved after every function is analyzed.
type atom struct {
	kind atomKind
	fn   *ssa.Function
	idx  int
	obj  *types.Var // field or package-level variable
	val  ssa.Value  // captured local (an *ssa.Alloc)
	src  *source
}

func (a atom) isNode() bool { return a.kind >= atomParam }

type atomID int32

// set is a sorted list of distinct atoms.
type set []atomID

// union returns a itself when b adds nothing, so len(union(a, b)) > len(a)
// tells whether a grew.
func union(a, b set) set {
	if len(b) == 0 {
		return a
	}
	if len(a) == 0 {
		return b
	}
	i, j := 0, 0
	var out set
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			if out != nil {
				out = append(out, a[i])
			}
			i++
			j++
		case a[i] < b[j]:
			if out != nil {
				out = append(out, a[i])
			}
			i++
		default:
			if out == nil {
				out = make(set, i, len(a)+len(b)-j)
				copy(out, a[:i])
			}
			out = append(out, b[j])
			j++
		}
	}
	if j < len(b) {
		if out == nil {
			out = make(set, i, len(a)+len(b)-j)
			copy(out, a[:i])
		}
		out = append(out, b[j:]...)
	}
	if out == nil {
		return a
	}
	return append(out, a[i:]...)
}

type atoms struct {
	list    []atom
	ids     map[atom]atomID
	sources map[source]*source
}

func newAtoms() *atoms {
	return &atoms{ids: map[atom]atomID{}, sources: map[source]*source{}}
}

func (t *atoms) id(a atom) atomID {
	if id, ok := t.ids[a]; ok {
		return id
	}
	id := atomID(len(t.list))
	t.list = append(t.list, a)
	t.ids[a] = id
	return id
}

func (t *atoms) one(a atom) set { return set{t.id(a)} }

func (t *atoms) source(s source) *source {
	if p, ok := t.sources[s]; ok {
		return p
	}
	p := &s
	t.sources[s] = p
	return p
}

func (t *atoms) get(id atomID) atom { return t.list[id] }
