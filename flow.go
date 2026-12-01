package cardinalint

import (
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// A frame holds the analysis state of one function: the atoms of each
// value, relative to the function (its parameters appear as atomParam),
// and what is stored into the containers it allocates.
type frame struct {
	fn      *ssa.Function
	vals    map[ssa.Value]set
	tuples  map[ssa.Value][]set
	content map[ssa.Value]set // local Alloc, MakeSlice and MakeMap → stored atoms
	// stores holds, for each parameter, what the function stores through
	// it (into the map, slice or struct it points to).
	stores  []set
	changed bool
}

// analyzeFunc runs the function's instructions to a fixed point.
func (a *state) analyzeFunc(fr *frame) {
	for {
		fr.changed = false
		for _, b := range fr.fn.Blocks {
			for _, instr := range b.Instrs {
				a.visit(fr, instr)
			}
		}
		if !fr.changed {
			return
		}
	}
}

// summarize returns the atoms of each result of fr's function.
func (a *state) summarize(fr *frame) []set {
	out := make([]set, fr.fn.Signature.Results().Len())
	for _, r := range a.ix.returns[fr.fn] {
		for i, v := range r.Results {
			out[i] = union(out[i], a.use(fr, v, r.Block()))
		}
	}
	return out
}

func (a *state) visit(fr *frame, instr ssa.Instruction) {
	blk := instr.Block()
	switch in := instr.(type) {
	case *ssa.Store:
		a.store(fr, in.Addr, a.use(fr, in.Val, blk))
		return
	case *ssa.MapUpdate:
		a.store(fr, in.Map, a.use(fr, in.Value, blk))
		return
	case *ssa.MakeClosure:
		fn := in.Fn.(*ssa.Function)
		for i, bound := range in.Bindings {
			a.flowInto(in, atom{kind: atomFreeVar, fn: fn, idx: i}, a.use(fr, bound, blk))
		}
		return
	case ssa.CallInstruction:
		a.call(fr, in)
		return
	}
	v, ok := instr.(ssa.Value)
	if !ok {
		return
	}
	if tup, ok := v.Type().(*types.Tuple); ok {
		a.setTuple(fr, v, a.tupleOf(fr, v, tup))
		return
	}
	a.setVal(fr, v, a.transfer(fr, v))
}

// transfer computes the atoms of a value defined by a non-call instruction.
func (a *state) transfer(fr *frame, v ssa.Value) set {
	blk := v.(ssa.Instruction).Block()
	switch v := v.(type) {
	case *ssa.Alloc:
		s := fr.content[v]
		if a.ix.captured[v] {
			s = union(s, a.atoms.one(atom{kind: atomCell, val: v}))
		}
		return s
	case *ssa.MakeSlice, *ssa.MakeMap:
		return fr.content[v]
	case *ssa.Phi:
		var s set
		for i, e := range v.Edges {
			s = union(s, a.useEdge(fr, e, v.Block().Preds[i], v.Block()))
		}
		return s
	case *ssa.UnOp:
		if v.Op == token.MUL {
			return a.use(fr, v.X, blk) // a pointer holds what is stored through it
		}
	case *ssa.BinOp:
		if v.Op == token.ADD {
			return union(a.use(fr, v.X, blk), a.use(fr, v.Y, blk))
		}
	case *ssa.ChangeType:
		return a.use(fr, v.X, blk)
	case *ssa.Convert:
		return a.use(fr, v.X, blk)
	case *ssa.MultiConvert:
		return a.use(fr, v.X, blk)
	case *ssa.ChangeInterface:
		return a.use(fr, v.X, blk)
	case *ssa.MakeInterface:
		return a.use(fr, v.X, blk)
	case *ssa.SliceToArrayPointer:
		return a.use(fr, v.X, blk)
	case *ssa.TypeAssert:
		return a.use(fr, v.X, blk)
	case *ssa.Slice:
		return a.use(fr, v.X, blk)
	case *ssa.Index:
		return a.use(fr, v.X, blk)
	case *ssa.IndexAddr:
		return a.use(fr, v.X, blk)
	case *ssa.Lookup:
		return union(a.use(fr, v.X, blk), a.containerSource(fr, v.X, v.Pos()))
	case *ssa.Range:
		return union(a.use(fr, v.X, blk), a.containerSource(fr, v.X, v.Pos()))
	case *ssa.Field:
		return a.fieldSym(fr, v.X, v.Field, v.Pos())
	case *ssa.FieldAddr:
		return a.fieldSym(fr, v.X, v.Field, v.Pos())
	case *ssa.Extract:
		if t := fr.tuples[v.Tuple]; v.Index < len(t) {
			return t[v.Index]
		}
	}
	return nil
}

// tupleOf computes the atoms of each component of a tuple-valued
// non-call instruction.
func (a *state) tupleOf(fr *frame, v ssa.Value, tup *types.Tuple) []set {
	blk := v.(ssa.Instruction).Block()
	out := make([]set, tup.Len())
	switch v := v.(type) {
	case *ssa.Lookup: // v, ok := m[k]
		out[0] = union(a.use(fr, v.X, blk), a.containerSource(fr, v.X, v.Pos()))
	case *ssa.TypeAssert: // v, ok := x.(T)
		out[0] = a.use(fr, v.X, blk)
	case *ssa.Next: // ok, k, v := range m
		// Values carry the container's atoms. Map keys are not tracked
		// (path parameter names are not path parameters); string
		// iteration yields numbers only.
		out[2] = a.use(fr, v.Iter, blk)
	}
	return a.filterTuple(tup, out)
}

func (a *state) filterTuple(tup *types.Tuple, out []set) []set {
	for i := range out {
		if !carries(tup.At(i).Type()) {
			out[i] = nil
		}
	}
	return out
}

var errorType = types.Universe.Lookup("error").Type()

// use returns the atoms of value v where an instruction of block b uses it.
// Every operand is read through use (or useEdge), so the guards of the
// function (guards.go) can bound the value at that use.
func (a *state) use(fr *frame, v ssa.Value, b *ssa.BasicBlock) set {
	s := a.sym(fr, v)
	if len(s) == 0 || b == nil {
		return s
	}
	if a.guardsOf(fr.fn).boundedAt(v, b) {
		return nil
	}
	return a.guardedSources(fr.fn, s, func(f *statusFlow) bool { return f.deadAt(b) })
}

// useEdge returns the atoms of value v where the phi of block to uses it
// for the edge from → to.
func (a *state) useEdge(fr *frame, v ssa.Value, from, to *ssa.BasicBlock) set {
	s := a.sym(fr, v)
	if len(s) == 0 {
		return s
	}
	if a.guardsOf(fr.fn).boundedOn(v, from, to) {
		return nil
	}
	return a.guardedSources(fr.fn, s, func(f *statusFlow) bool { return f.deadOn(from, to) })
}

// sym returns the atoms of value v in frame fr.
func (a *state) sym(fr *frame, v ssa.Value) set {
	if !carries(v.Type()) {
		return nil
	}
	switch v := v.(type) {
	case *ssa.Parameter:
		return a.atoms.one(atom{kind: atomParam, fn: v.Parent(), idx: paramIndex(v)})
	case *ssa.FreeVar:
		return a.atoms.one(atom{kind: atomFreeVar, fn: v.Parent(), idx: freeVarIndex(v)})
	case *ssa.Global:
		return a.atoms.one(atom{kind: atomGlobal, val: v})
	case *ssa.Const, *ssa.Function, *ssa.Builtin:
		return nil
	}
	return fr.vals[v]
}

// carries reports whether values of type t can hold client-controlled
// data: strings, byte slices, containers, pointers (unsafe ones too, the
// type of SSA range iterators), interfaces and structs can; bools,
// numbers, funcs and channels cannot. Errors do not either: their text
// (err.Error()) is not a label source.
func carries(t types.Type) bool {
	if types.Identical(t, errorType) {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Info()&types.IsString != 0 || u.Kind() == types.UnsafePointer
	case *types.Signature, *types.Chan:
		return false
	}
	return true
}

func (a *state) setVal(fr *frame, v ssa.Value, s set) {
	if !carries(v.Type()) {
		return
	}
	old := fr.vals[v]
	if s = union(old, s); len(s) > len(old) {
		fr.vals[v] = s
		fr.changed = true
	}
}

func (a *state) setTuple(fr *frame, v ssa.Value, s []set) {
	old := fr.tuples[v]
	if old == nil {
		old = make([]set, len(s))
		fr.tuples[v] = old
	}
	for i := range s {
		if u := union(old[i], s[i]); len(u) > len(old[i]) {
			old[i] = u
			fr.changed = true
		}
	}
}

// fieldSym returns the atoms of field i of x (a struct, or a pointer to
// one, at pos): a source when the table says so and x is an incoming
// request object, otherwise whatever the package stores in that field.
func (a *state) fieldSym(fr *frame, x ssa.Value, i int, pos token.Pos) set {
	f := fieldVar(x.Type(), i)
	if f == nil {
		return nil
	}
	if m, ok := fieldMember(x.Type(), f); ok {
		if rule, ok := a.reg.sources[m]; ok {
			if rule.when != nil && !rule.when(a.ix, fr.fn) {
				return nil
			}
			src := a.ruleSource(rule, fr.fn, pos)
			if rule.base == noBase {
				return a.atoms.one(atom{kind: atomSource, src: src})
			}
			if s := a.requestSource(fr.fn, x, src); len(s) > 0 {
				return s
			}
		}
		if _, ok := a.reg.requests[m]; ok || a.reg.bounded[m] {
			return nil
		}
	}
	return a.atoms.one(atom{kind: atomField, obj: f})
}

// containerSource returns a source when x, indexed or ranged over at pos,
// is a request object whose elements are client-controlled (http.Header).
func (a *state) containerSource(fr *frame, x ssa.Value, pos token.Pos) set {
	m, ok := typeMember(x.Type())
	if !ok {
		return nil
	}
	rule, ok := a.reg.containerSources[m]
	if !ok {
		return nil
	}
	return a.requestSource(fr.fn, x, a.sourceAt(rule.desc, pos))
}

func (a *state) sourceAt(desc string, pos token.Pos) *source {
	return a.atoms.source(source{desc: desc, expr: a.text.at(pos), pos: pos})
}

// ruleSource returns the source a rule yields where function fn reads it
// at pos.
func (a *state) ruleSource(rule sourceRule, fn *ssa.Function, pos token.Pos) *source {
	src := source{desc: rule.desc, expr: a.text.at(pos), pos: pos}
	if rule.unless != nil {
		src.guard, src.fn = rule.unless, fn
	}
	return a.atoms.source(src)
}

// store records that atoms s are written through addr.
func (a *state) store(fr *frame, addr ssa.Value, s set) {
	if len(s) == 0 {
		return
	}
	a.storeRoots(fr, addr, s, map[ssa.Value]bool{})
}

func (a *state) storeRoots(fr *frame, addr ssa.Value, s set, seen map[ssa.Value]bool) {
	if seen[addr] {
		return
	}
	seen[addr] = true
	switch p := addr.(type) {
	case *ssa.Alloc, *ssa.MakeSlice, *ssa.MakeMap:
		old := fr.content[p]
		if u := union(old, s); len(u) > len(old) {
			fr.content[p] = u
			fr.changed = true
		}
	case *ssa.FieldAddr:
		if f := fieldVar(p.X.Type(), p.Field); f != nil {
			a.edge(atom{kind: atomField, obj: f}, s)
		}
		// The whole struct holds what its fields hold, so a struct
		// literal used as a value (attribute.KeyValue{Value: ...})
		// carries them. Reads of a field still see only that field.
		a.storeRoots(fr, p.X, s, seen)
	case *ssa.Field:
		if f := fieldVar(p.X.Type(), p.Field); f != nil {
			a.edge(atom{kind: atomField, obj: f}, s)
		}
	case *ssa.Global:
		a.edge(atom{kind: atomGlobal, val: p}, s)
	case *ssa.IndexAddr:
		a.storeRoots(fr, p.X, s, seen)
	case *ssa.Slice:
		a.storeRoots(fr, p.X, s, seen)
	case *ssa.ChangeType:
		a.storeRoots(fr, p.X, s, seen)
	case *ssa.MakeInterface:
		a.storeRoots(fr, p.X, s, seen)
	case *ssa.TypeAssert:
		a.storeRoots(fr, p.X, s, seen)
	case *ssa.UnOp:
		if p.Op == token.MUL {
			a.storeRoots(fr, p.X, s, seen) // a container loaded from a location
		}
	case *ssa.Phi:
		for _, e := range p.Edges {
			a.storeRoots(fr, e, s, seen)
		}
	case *ssa.Parameter:
		// A store into what a parameter points to (an out-parameter, or
		// a method writing into its receiver): each call stores the
		// atoms, rewritten for its arguments, into its own argument.
		if i := paramIndex(p); p.Parent() == fr.fn && i >= 0 {
			if old := fr.stores[i]; len(union(old, s)) > len(old) {
				fr.stores[i] = union(old, s)
				fr.changed = true
			}
		}
	case *ssa.FreeVar:
		// A store into a variable captured from the enclosing function.
		for _, b := range a.ix.bindings(p) {
			a.storeForeign(b, s)
		}
	}
}

// storeForeign records a store into a location of another function, seen
// through a closure binding.
func (a *state) storeForeign(addr ssa.Value, s set) {
	switch p := addr.(type) {
	case *ssa.Alloc:
		a.edge(atom{kind: atomCell, val: p}, s)
	case *ssa.FreeVar:
		for _, b := range a.ix.bindings(p) {
			a.storeForeign(b, s)
		}
	case *ssa.FieldAddr:
		if f := fieldVar(p.X.Type(), p.Field); f != nil {
			a.edge(atom{kind: atomField, obj: f}, s)
		}
	case *ssa.Global:
		a.edge(atom{kind: atomGlobal, val: p}, s)
	}
}

// edge records that atoms s flow into node n of the package flow graph.
func (a *state) edge(n atom, s set) {
	if len(s) == 0 {
		return
	}
	id := a.atoms.id(n)
	a.graph[id] = union(a.graph[id], s)
}
