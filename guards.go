package cardinalint

import (
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// Guards are branch conditions that bound a value where it is used. Every
// operand read goes through state.use (or useEdge for a phi edge), which
// asks the function's guards about the block (or edge) of the read:
//
//   - A branch edge bounds a value v when taking it proves v belongs to a
//     finite set: v == constant on the true edge, v != constant on the
//     false edge, or a successful lookup of v in an allowlist map (see
//     allowlist). It also bounds the operands of a string concatenation
//     v is made of (a prefix or suffix of a member of a finite set is one
//     of finitely many strings). v is bounded at a block when every path
//     into the block takes such an edge after v is defined (a must
//     analysis over the CFG, using SSA dominance for "after v is
//     defined"). A bounded value carries nothing.
//   - A source with a statusGuard (fiber's c.Route().Path in the
//     ErrorHandler) is unbounded only while the function's error is an
//     error of a given type and status code. A forward analysis tracks
//     which of those codes are still possible along each path; where none
//     is, the source is dropped.

// A statusGuard bounds a source that is unbounded only while the error
// parameter of the function that reads it is an errType (or a pointer to
// one) whose int field holds one of codes. Fiber's ErrorHandler sees the
// raw path in c.Route().Path only for a *fiber.Error with the Code of a
// request that reached no route, so a branch that rules all of them out
// (errors.As or a type assertion failing, fe.Code compared to constants or
// a range) bounds it.
type statusGuard struct {
	errType member
	field   string
	codes   []int64
}

type cfgEdge struct{ from, to *ssa.BasicBlock }

// funcGuards is what the branch conditions of one function prove.
type funcGuards struct {
	fn *ssa.Function
	// bounds maps a branch edge to the values taking it bounds.
	bounds map[cfgEdge][]ssa.Value
	// bounded maps each value some edge bounds to whether it is bounded
	// on entry to each block (by block index), computed on demand.
	bounded map[ssa.Value][]bool
	status  map[*statusGuard]*statusFlow
}

func (a *state) guardsOf(fn *ssa.Function) *funcGuards {
	if g, ok := a.guards[fn]; ok {
		return g
	}
	g := &funcGuards{
		fn:      fn,
		bounds:  map[cfgEdge][]ssa.Value{},
		bounded: map[ssa.Value][]bool{},
		status:  map[*statusGuard]*statusFlow{},
	}
	for _, b := range fn.Blocks {
		cond, t, f := branch(b)
		if cond == nil {
			continue
		}
		for _, e := range []struct {
			to    *ssa.BasicBlock
			truth bool
		}{{t, true}, {f, false}} {
			vs := a.condBounds(cond, e.truth)
			if len(vs) == 0 {
				continue
			}
			g.bounds[cfgEdge{b, e.to}] = vs
			for _, v := range vs {
				g.bounded[v] = nil
			}
		}
	}
	a.guards[fn] = g
	return g
}

// branch returns the condition and the true and false successors of a
// block that ends in a two-way branch.
func branch(b *ssa.BasicBlock) (ssa.Value, *ssa.BasicBlock, *ssa.BasicBlock) {
	if len(b.Instrs) == 0 || len(b.Succs) != 2 || b.Succs[0] == b.Succs[1] {
		return nil, nil, nil
	}
	in, ok := b.Instrs[len(b.Instrs)-1].(*ssa.If)
	if !ok {
		return nil, nil, nil
	}
	return in.Cond, b.Succs[0], b.Succs[1]
}

// condBounds returns the values that condition c having value truth
// limits to a finite set.
func (a *state) condBounds(c ssa.Value, truth bool) []ssa.Value {
	switch c := c.(type) {
	case *ssa.UnOp:
		if c.Op == token.NOT {
			return a.condBounds(c.X, !truth)
		}
	case *ssa.BinOp:
		if c.Op == token.EQL && truth || c.Op == token.NEQ && !truth {
			if _, ok := c.Y.(*ssa.Const); ok {
				return keyParts(c.X)
			}
			if _, ok := c.X.(*ssa.Const); ok {
				return keyParts(c.Y)
			}
		}
	case *ssa.Extract: // _, ok := m[k]
		if l, ok := c.Tuple.(*ssa.Lookup); ok && c.Index == 1 && truth && a.allowlist(l.X) {
			return keyParts(l.Index)
		}
	case *ssa.Lookup: // m[k] of a map[K]bool
		if b, ok := c.Type().Underlying().(*types.Basic); ok && b.Kind() == types.Bool && !c.CommaOk && truth && a.allowlist(c.X) {
			return keyParts(c.Index)
		}
	}
	return nil
}

// keyParts returns k and the values k is made of by string concatenation
// and conversions: if k belongs to a finite set, so does each of them.
func keyParts(k ssa.Value) []ssa.Value {
	out := []ssa.Value{k}
	switch k := k.(type) {
	case *ssa.BinOp:
		if k.Op == token.ADD && isString(k.Type()) {
			out = append(out, keyParts(k.X)...)
			out = append(out, keyParts(k.Y)...)
		}
	case *ssa.ChangeType:
		out = append(out, keyParts(k.X)...)
	case *ssa.MakeInterface:
		out = append(out, keyParts(k.X)...)
	case *ssa.Convert:
		if isStringOrBytes(k.X.Type()) && isStringOrBytes(k.Type()) {
			out = append(out, keyParts(k.X)...)
		}
	}
	return out
}

func isString(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&types.IsString != 0
}

func isStringOrBytes(t types.Type) bool {
	if isString(t) {
		return true
	}
	s, ok := t.Underlying().(*types.Slice)
	if !ok {
		return false
	}
	b, ok := s.Elem().Underlying().(*types.Basic)
	return ok && b.Kind() == types.Byte
}

// boundedAt reports whether v is bounded on entry to block b.
func (g *funcGuards) boundedAt(v ssa.Value, b *ssa.BasicBlock) bool {
	in := g.boundedIn(v)
	return in != nil && in[b.Index]
}

// boundedOn reports whether v is bounded on the edge from → to.
func (g *funcGuards) boundedOn(v ssa.Value, from, to *ssa.BasicBlock) bool {
	in := g.boundedIn(v)
	return in != nil && (in[from.Index] || g.edgeBounds(v, from, to))
}

func (g *funcGuards) edgeBounds(v ssa.Value, from, to *ssa.BasicBlock) bool {
	for _, w := range g.bounds[cfgEdge{from, to}] {
		if w == v {
			return true
		}
	}
	return false
}

// boundedIn returns, per block, whether every path into the block takes
// an edge bounding v after v is defined; nil when no edge bounds v. It is
// the greatest fixed point of
//
//	in(b) = def(v) strictly dominates b and, for every predecessor p,
//	        the edge p → b bounds v or in(p)
//
// SSA values are defined once, so a bound taken after the definition
// holds until any later use the definition dominates.
func (g *funcGuards) boundedIn(v ssa.Value) []bool {
	in, ok := g.bounded[v]
	if !ok || in != nil {
		return in
	}
	var def *ssa.BasicBlock
	if instr, ok := v.(ssa.Instruction); ok {
		def = instr.Block()
	}
	in = make([]bool, len(g.fn.Blocks))
	for _, b := range g.fn.Blocks {
		in[b.Index] = b.Index > 0 && len(b.Preds) > 0 && (def == nil || def != b && def.Dominates(b))
	}
	for changed := true; changed; {
		changed = false
		for _, b := range g.fn.Blocks {
			if !in[b.Index] {
				continue
			}
			for _, p := range b.Preds {
				if !in[p.Index] && !g.edgeBounds(v, p, b) {
					in[b.Index] = false
					changed = true
					break
				}
			}
		}
	}
	g.bounded[v] = in
	return in
}

// allowlist reports whether x, the map of a lookup, is read from an
// allowlist: an unexported package-level variable or struct field of the
// package holding a map whose keys are all bounded (see finite), which
// is never written otherwise nor shared. A package-level map literal of
// constants that nothing writes is one; so is a map filled from fiber's
// registered routes (app.GetRoutes()).
func (a *state) allowlist(x ssa.Value) bool {
	if _, ok := x.Type().Underlying().(*types.Map); !ok {
		return false
	}
	var loc *types.Var
	switch x := x.(type) {
	case *ssa.UnOp:
		if x.Op != token.MUL {
			return false
		}
		switch p := x.X.(type) {
		case *ssa.Global:
			loc, _ = p.Object().(*types.Var)
		case *ssa.FieldAddr:
			loc = fieldVar(p.X.Type(), p.Field)
		}
	case *ssa.Field:
		loc = fieldVar(x.X.Type(), x.Field)
	}
	if loc == nil || loc.Exported() || loc.Pkg() != a.pass.Pkg {
		return false
	}
	if ok, done := a.allowlists[loc]; done {
		return ok
	}
	a.allowlists[loc] = false // a use that reaches loc again is not a proof
	ok := a.readOnlyMap(loc)
	a.allowlists[loc] = ok
	return ok
}

// readOnlyMap reports whether every use of location loc (a package-level
// variable or a struct field) in the package stores a fresh map with
// bounded keys into it, or reads the map it holds without sharing it.
func (a *state) readOnlyMap(loc *types.Var) bool {
	var ops []*ssa.Value
	for _, fn := range a.ix.funcs {
		for _, b := range fn.Blocks {
			for _, instr := range b.Instrs {
				switch in := instr.(type) {
				case *ssa.FieldAddr:
					if fieldVar(in.X.Type(), in.Field) == loc && !a.mapAddrUses(in, loc) {
						return false
					}
				case *ssa.Field:
					if fieldVar(in.X.Type(), in.Field) == loc && !a.mapReads(in) {
						return false
					}
				}
				if loc.IsField() {
					continue
				}
				ops = instr.Operands(ops[:0])
				for _, op := range ops {
					if g, ok := (*op).(*ssa.Global); ok && g.Object() == loc && !a.mapAddrUse(instr, g, loc) {
						return false
					}
				}
			}
		}
	}
	return true
}

// mapAddrUses reports whether every use of addr, the address of loc, is
// a store of a fresh map or a load whose map is only read.
func (a *state) mapAddrUses(addr ssa.Value, loc *types.Var) bool {
	refs := addr.Referrers()
	if refs == nil {
		return false
	}
	for _, r := range *refs {
		if !a.mapAddrUse(r, addr, loc) {
			return false
		}
	}
	return true
}

func (a *state) mapAddrUse(instr ssa.Instruction, addr ssa.Value, loc *types.Var) bool {
	switch in := instr.(type) {
	case *ssa.Store:
		return in.Addr == addr && in.Val != addr && a.freshMap(in.Val, loc)
	case *ssa.UnOp:
		return in.Op == token.MUL && a.mapReads(in)
	case *ssa.DebugRef:
		return true
	}
	return false
}

// mapReads reports whether map m is only read (looked up, ranged over,
// measured, deleted from), or written with bounded keys.
func (a *state) mapReads(m ssa.Value) bool {
	refs := m.Referrers()
	return refs != nil && a.mapRefsRead(m, *refs)
}

// mapRefsRead is mapReads for the instructions refs that use m.
func (a *state) mapRefsRead(m ssa.Value, refs []ssa.Instruction) bool {
	for _, r := range refs {
		switch in := r.(type) {
		case *ssa.Lookup:
			if in.X != m || in.Index == m {
				return false
			}
		case *ssa.Range:
		case *ssa.MapUpdate:
			if in.Map != m || in.Key == m || in.Value == m || !a.finite(in.Key) {
				return false
			}
		case *ssa.DebugRef:
		case *ssa.Call:
			b, ok := in.Call.Value.(*ssa.Builtin)
			if !ok || len(in.Call.Args) == 0 || in.Call.Args[0] != m {
				return false
			}
			switch b.Name() {
			case "len", "delete", "clear":
			default:
				return false
			}
		default:
			return false
		}
	}
	return true
}

// freshMap reports whether v, stored into loc, is nil or a map made for it:
// stored nowhere else, and otherwise only read or written with bounded
// keys.
func (a *state) freshMap(v ssa.Value, loc *types.Var) bool {
	switch v := v.(type) {
	case *ssa.Const:
		return v.IsNil()
	case *ssa.MakeMap:
		var rest []ssa.Instruction
		for _, r := range *v.Referrers() {
			st, ok := r.(*ssa.Store)
			if !ok {
				rest = append(rest, r)
				continue
			}
			if st.Val != v || !isLocation(st.Addr, loc) {
				return false
			}
		}
		return a.mapRefsRead(v, rest)
	}
	return false
}

func isLocation(addr ssa.Value, loc *types.Var) bool {
	switch p := addr.(type) {
	case *ssa.Global:
		return p.Object() == loc
	case *ssa.FieldAddr:
		return fieldVar(p.X.Type(), p.Field) == loc
	}
	return false
}

// finite reports whether v can take only finitely many values: it is
// computed by deterministic operations (string and arithmetic operators,
// conversions, slicing, the package's functions, modeled transforms) from
// constants and route tables (fiber's app.GetRoutes()). A function of
// finitely many inputs has finitely many results.
func (a *state) finite(v ssa.Value) bool {
	return a.finiteIn(v, nil, map[ssa.Value]bool{})
}

// finiteEnv binds the parameters of a function of the package to the
// arguments of the call finite is following.
type finiteEnv struct {
	callee *ssa.Function
	args   []ssa.Value
	parent *finiteEnv
	depth  int
}

const finiteDepth = 8

func (a *state) finiteIn(v ssa.Value, env *finiteEnv, seen map[ssa.Value]bool) bool {
	if seen[v] {
		return false // a value derived from itself (a loop) may grow
	}
	seen[v] = true
	defer delete(seen, v)
	switch v := v.(type) {
	case *ssa.Const:
		return true
	case *ssa.Parameter:
		if env != nil && v.Parent() == env.callee {
			if i := paramIndex(v); i >= 0 && i < len(env.args) {
				return a.finiteIn(env.args[i], env.parent, seen)
			}
		}
	case *ssa.BinOp:
		return a.finiteIn(v.X, env, seen) && a.finiteIn(v.Y, env, seen)
	case *ssa.UnOp:
		if v.Op == token.MUL {
			return a.finiteLoad(v.X, env, seen)
		}
		return a.finiteIn(v.X, env, seen)
	case *ssa.ChangeType:
		return a.finiteIn(v.X, env, seen)
	case *ssa.Convert:
		return a.finiteIn(v.X, env, seen)
	case *ssa.MultiConvert:
		return a.finiteIn(v.X, env, seen)
	case *ssa.MakeInterface:
		return a.finiteIn(v.X, env, seen)
	case *ssa.ChangeInterface:
		return a.finiteIn(v.X, env, seen)
	case *ssa.Slice:
		return a.finiteIn(v.X, env, seen)
	case *ssa.Field:
		return a.finiteIn(v.X, env, seen)
	case *ssa.Index:
		return a.finiteIn(v.X, env, seen)
	case *ssa.Extract:
		return a.finiteIn(v.Tuple, env, seen)
	case *ssa.Phi:
		for _, e := range v.Edges {
			if !a.finiteIn(e, env, seen) {
				return false
			}
		}
		return true
	case *ssa.Call:
		return a.finiteCall(&v.Call, env, seen)
	case *ssa.Alloc:
		return a.finiteLocal(v, env, seen)
	}
	return false
}

// finiteLoad reports whether the value loaded through ptr is finite: an
// element or field of a finite value (a pointer into a local variable
// that only finite values are stored into is one).
func (a *state) finiteLoad(ptr ssa.Value, env *finiteEnv, seen map[ssa.Value]bool) bool {
	switch p := ptr.(type) {
	case *ssa.FieldAddr:
		return a.finiteIn(p.X, env, seen)
	case *ssa.IndexAddr:
		return a.finiteIn(p.X, env, seen)
	case *ssa.Alloc:
		return a.finiteIn(p, env, seen)
	}
	return false
}

// finiteLocal reports whether only finite values are stored into local
// variable p, as a whole or into its fields and elements, and its address
// is used only to load and store them.
func (a *state) finiteLocal(p ssa.Value, env *finiteEnv, seen map[ssa.Value]bool) bool {
	refs := p.Referrers()
	if refs == nil {
		return false
	}
	for _, r := range *refs {
		switch in := r.(type) {
		case *ssa.Store:
			if in.Addr != p || !a.finiteIn(in.Val, env, seen) {
				return false
			}
		case *ssa.FieldAddr, *ssa.IndexAddr:
			if !a.finiteLocal(in.(ssa.Value), env, seen) {
				return false
			}
		case *ssa.UnOp:
			if in.Op != token.MUL {
				return false
			}
		case *ssa.DebugRef:
		default:
			return false
		}
	}
	return true
}

func (a *state) finiteCall(cc *ssa.CallCommon, env *finiteEnv, seen map[ssa.Value]bool) bool {
	callee := cc.StaticCallee()
	if callee == nil {
		return false
	}
	if a.ix.inPkg[callee] {
		depth := 0
		if env != nil {
			depth = env.depth + 1
		}
		if depth > finiteDepth {
			return false
		}
		inner := &finiteEnv{callee: callee, args: cc.Args, parent: env, depth: depth}
		for _, r := range a.ix.returns[callee] {
			for _, res := range r.Results {
				if !a.finiteIn(res, inner, seen) {
					return false
				}
			}
		}
		return len(a.ix.returns[callee]) > 0
	}
	m, ok := funcMember(calleeObject(callee))
	if !ok {
		return false
	}
	if a.reg.routeTables[m] {
		return true
	}
	if _, ok := a.reg.transforms[m]; ok || a.reg.transformPkgs[m.pkg] {
		for _, arg := range cc.Args {
			if !a.finiteIn(arg, env, seen) {
				return false
			}
		}
		return true
	}
	return false
}

// statusFlow tracks, for one function and status guard, which of the
// guard's codes the function's error may still have on entry to each
// block, assuming the error is the guard's type with one of them.
type statusFlow struct {
	g        *statusGuard
	errParam *ssa.Parameter
	asCalls  map[ssa.Value]bool // errors.As(err, &fe) with fe of the guard's type
	asTarget map[ssa.Value]bool // those fe variables
	asserts  map[ssa.Value]bool // err.(*T) with T the guard's type
	in       []uint64           // bit i: codes[i] is possible
}

// statusFlowOf returns the status flow of guard sg in fn, or nil when fn
// has no single error parameter to reason about.
func (a *state) statusFlowOf(fn *ssa.Function, sg *statusGuard) *statusFlow {
	g := a.guardsOf(fn)
	if f, ok := g.status[sg]; ok {
		return f
	}
	f := a.newStatusFlow(fn, sg)
	g.status[sg] = f
	return f
}

func (a *state) newStatusFlow(fn *ssa.Function, sg *statusGuard) *statusFlow {
	var errParam *ssa.Parameter
	for _, p := range fn.Params {
		if types.Identical(p.Type(), errorType) {
			if errParam != nil {
				return nil
			}
			errParam = p
		}
	}
	if errParam == nil || len(sg.codes) == 0 || len(sg.codes) > 64 {
		return nil
	}
	f := &statusFlow{
		g:        sg,
		errParam: errParam,
		asCalls:  map[ssa.Value]bool{},
		asTarget: map[ssa.Value]bool{},
		asserts:  map[ssa.Value]bool{},
		in:       make([]uint64, len(fn.Blocks)),
	}
	for _, b := range fn.Blocks {
		for _, instr := range b.Instrs {
			switch in := instr.(type) {
			case *ssa.Call:
				if target := f.errorsAsTarget(&in.Call); target != nil {
					f.asCalls[in] = true
					f.asTarget[target] = true
				}
			case *ssa.TypeAssert:
				if in.X == errParam && f.isGuardType(in.AssertedType) {
					f.asserts[in] = true
				}
			}
		}
	}
	full := uint64(1)<<len(sg.codes) - 1
	f.in[0] = full
	if fn.Recover != nil {
		f.in[fn.Recover.Index] = full
	}
	for changed := true; changed; {
		changed = false
		for _, b := range fn.Blocks {
			m := f.in[b.Index]
			for _, p := range b.Preds {
				m |= f.out(p, b)
			}
			if m != f.in[b.Index] {
				f.in[b.Index] = m
				changed = true
			}
		}
	}
	return f
}

// errorsAsTarget returns fe of a call errors.As(err, &fe) on the error
// parameter, with fe of the guard's type.
func (f *statusFlow) errorsAsTarget(cc *ssa.CallCommon) ssa.Value {
	callee := cc.StaticCallee()
	if callee == nil || len(cc.Args) != 2 || cc.Args[0] != f.errParam {
		return nil
	}
	if m, ok := funcMember(calleeObject(callee)); !ok || m != fn("errors", "As") {
		return nil
	}
	mi, ok := cc.Args[1].(*ssa.MakeInterface)
	if !ok {
		return nil
	}
	alloc, ok := mi.X.(*ssa.Alloc)
	if !ok {
		return nil
	}
	if p, ok := alloc.Type().Underlying().(*types.Pointer); !ok || !f.isGuardType(p.Elem()) {
		return nil
	}
	return alloc
}

func (f *statusFlow) isGuardType(t types.Type) bool {
	m, ok := typeMember(t)
	return ok && m == f.g.errType
}

func (f *statusFlow) deadAt(b *ssa.BasicBlock) bool { return f.in[b.Index] == 0 }

func (f *statusFlow) deadOn(from, to *ssa.BasicBlock) bool { return f.out(from, to) == 0 }

// out returns the codes still possible on the edge from → to.
func (f *statusFlow) out(from, to *ssa.BasicBlock) uint64 {
	m := f.in[from.Index]
	cond, t, _ := branch(from)
	if cond == nil || m == 0 {
		return m
	}
	return f.transfer(cond, to == t, m)
}

// transfer returns the codes of m that remain possible when condition c
// has value truth.
func (f *statusFlow) transfer(c ssa.Value, truth bool, m uint64) uint64 {
	switch c := c.(type) {
	case *ssa.UnOp:
		if c.Op == token.NOT {
			return f.transfer(c.X, !truth, m)
		}
	case *ssa.Call:
		if f.asCalls[c] && !truth {
			return 0 // the error is not of the guard's type
		}
	case *ssa.Extract:
		if f.asserts[c.Tuple] && c.Index == 1 && !truth {
			return 0
		}
	case *ssa.BinOp:
		if isNilConst(c.X) && c.Y == f.errParam || isNilConst(c.Y) && c.X == f.errParam {
			if c.Op == token.EQL && truth || c.Op == token.NEQ && !truth {
				return 0 // the error is nil
			}
			return m
		}
		op := c.Op
		code, k := c.X, c.Y
		if !f.isCode(code) {
			code, k = k, code
			op = swapCompare(op)
		}
		kc, ok := k.(*ssa.Const)
		if !f.isCode(code) || !ok || op == token.ILLEGAL || kc.Value == nil || kc.Value.Kind() != constant.Int {
			return m
		}
		for i, v := range f.g.codes {
			if constant.Compare(constant.MakeInt64(v), op, kc.Value) != truth {
				m &^= 1 << i
			}
		}
	}
	return m
}

// isCode reports whether v is the code field of the error, read from an
// errors.As target or a type assertion of the error parameter.
func (f *statusFlow) isCode(v ssa.Value) bool {
	ld, ok := v.(*ssa.UnOp)
	if !ok || ld.Op != token.MUL {
		return false
	}
	fa, ok := ld.X.(*ssa.FieldAddr)
	if !ok {
		return false
	}
	if fv := fieldVar(fa.X.Type(), fa.Field); fv == nil || fv.Name() != f.g.field {
		return false
	}
	switch e := fa.X.(type) {
	case *ssa.UnOp: // fe from errors.As(err, &fe)
		return e.Op == token.MUL && f.asTarget[e.X]
	case *ssa.TypeAssert: // err.(*T).Code
		return f.asserts[e]
	case *ssa.Extract: // fe, ok := err.(*T)
		return e.Index == 0 && f.asserts[e.Tuple]
	}
	return false
}

func isNilConst(v ssa.Value) bool {
	c, ok := v.(*ssa.Const)
	return ok && c.IsNil()
}

// swapCompare returns the comparison operator with its operands swapped,
// or token.ILLEGAL for another operator.
func swapCompare(op token.Token) token.Token {
	switch op {
	case token.EQL, token.NEQ:
		return op
	case token.LSS:
		return token.GTR
	case token.GTR:
		return token.LSS
	case token.LEQ:
		return token.GEQ
	case token.GEQ:
		return token.LEQ
	}
	return token.ILLEGAL
}

// guardedSources drops from s the sources with a status guard read in fn
// that dead reports dead for.
func (a *state) guardedSources(fn *ssa.Function, s set, dead func(*statusFlow) bool) set {
	var out set
	for i, id := range s {
		at := a.atoms.get(id)
		drop := false
		if (at.kind == atomSource || at.kind == atomCondSource) && at.src.guard != nil && at.src.fn == fn {
			if f := a.statusFlowOf(fn, at.src.guard); f != nil && dead(f) {
				drop = true
			}
		}
		switch {
		case drop && out == nil:
			out = append(make(set, 0, len(s)), s[:i]...)
		case !drop && out != nil:
			out = append(out, id)
		}
	}
	if out == nil {
		return s
	}
	return out
}
