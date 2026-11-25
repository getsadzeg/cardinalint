package cardinalint

import (
	"cmp"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/ssa"
)

// A source is one place client-controlled data enters the program.
type source struct {
	desc string    // what the value is, e.g. "request URL path"
	expr string    // the source expression, e.g. "r.URL.Path"
	via  string    // the function of another package it came through, if any
	pos  token.Pos // where it enters this package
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
	// atomSource is client-controlled data.
	atomSource atomKind = iota
	// atomCondSource is client-controlled data if parameter idx of fn is
	// an incoming request object.
	atomCondSource
	// atomParam is the value of parameter idx of fn.
	atomParam
	// atomFreeVar is the value of free variable idx of the closure fn.
	atomFreeVar
	// atomField is whatever is stored in a struct field, in any instance
	// (field-based).
	atomField
	// atomGlobal is whatever is stored in a package-level variable.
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

// atomID is an interned atom.
type atomID int32

// set is a sorted list of distinct atoms.
type set []atomID

// union returns the union of a and b. It returns a itself when b adds
// nothing, so len(union(a, b)) > len(a) tells whether a grew.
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

// atoms interns atoms and sources.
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

// firstSource returns the earliest source of a non-empty list, for the
// diagnostic message.
func firstSource(srcs []*source) *source {
	return slices.MinFunc(srcs, func(a, b *source) int {
		return cmp.Or(cmp.Compare(a.pos, b.pos), cmp.Compare(a.String(), b.String()))
	})
}
