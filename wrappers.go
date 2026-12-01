package cardinalint

import (
	"go/token"

	"golang.org/x/tools/go/ssa"
)

// Calls of generic functions of other packages, and of methods used as
// values, go through wrapper functions that go/ssa makes up. Their code has
// no position, so a sink call in a wrapper is reported where the values
// enter it.

// An entry is an instruction that passes values into a wrapper: a call with
// its arguments, or a method value with its receiver.
type entry struct {
	instr  ssa.Instruction
	values map[atomID]set // by parameter or free variable of the wrapper
}

type entryKey struct {
	wrapper *ssa.Function
	instr   ssa.Instruction
}

// isWrapper reports whether fn is a wrapper; unlike the package initializer,
// wrappers belong to no package.
func isWrapper(fn *ssa.Function) bool {
	return fn.Synthetic != "" && fn.Pkg == nil && fn.Blocks != nil
}

// flowInto records that instr passes atoms s into node n, a parameter or
// free variable.
func (a *state) flowInto(instr ssa.Instruction, n atom, s set) {
	if len(s) == 0 {
		return
	}
	a.edge(n, s)
	if !isWrapper(n.fn) {
		return
	}
	k := entryKey{n.fn, instr}
	e := a.entryAt[k]
	if e == nil {
		e = &entry{instr: instr, values: map[atomID]set{}}
		a.entryAt[k] = e
		a.entries[n.fn] = append(a.entries[n.fn], e)
	}
	id := a.atoms.id(n)
	e.values[id] = union(e.values[id], s)
}

// A sinkPlace is an instruction to report a sink call at.
type sinkPlace struct {
	instr  ssa.Instruction
	helper string
}

// places adds to out where the labels of a sink call at instr are to be
// reported: there, unless it is in a wrapper.
func (a *state) places(instr ssa.Instruction, helper string, labels set, out map[sinkPlace]set) []sinkPlace {
	fn := instr.Parent()
	if instr.Pos().IsValid() || !isWrapper(fn) {
		p := sinkPlace{instr, helper}
		old, seen := out[p]
		out[p] = union(old, labels)
		if seen {
			return nil
		}
		return []sinkPlace{p}
	}
	var order []sinkPlace
	for _, e := range a.entries[fn] {
		var entered set
		for _, id := range labels {
			entered = union(entered, e.values[id])
		}
		if len(entered) > 0 {
			order = append(order, a.places(e.instr, helper, entered, out)...)
		}
	}
	// What the wrapper reads itself, such as an embedded field.
	var own set
	for _, id := range labels {
		if at := a.atoms.get(id); at.fn != fn || at.kind != atomParam && at.kind != atomFreeVar {
			own = append(own, id)
		}
	}
	if len(own) > 0 {
		for _, ref := range a.ix.refs[fn] {
			order = append(order, a.places(ref, helper, own, out)...)
		}
	}
	return order
}

// position returns the position of instr, or of what uses its value when it
// is a conversion that is not in the source.
func position(instr ssa.Instruction) token.Pos {
	if pos := instr.Pos(); pos.IsValid() {
		return pos
	}
	switch v := instr.(type) {
	case *ssa.MakeInterface:
		return usePosition(v)
	case *ssa.ChangeType:
		return usePosition(v)
	}
	return instr.Parent().Pos()
}

func usePosition(v ssa.Value) token.Pos {
	for _, r := range *v.Referrers() {
		if pos := position(r); pos.IsValid() {
			return pos
		}
	}
	return v.Parent().Pos()
}
