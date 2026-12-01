package cardinalint

import (
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/ssa"
)

// A callSite is a call made in the package.
type callSite struct {
	caller *ssa.Function
	instr  ssa.CallInstruction
}

// index holds package-wide facts about the SSA code that the flow analysis
// looks up: the functions to analyze, who calls them, which closures bind
// which values, and what is stored in each field, global and captured
// local.
type index struct {
	funcs   []*ssa.Function
	inPkg   map[*ssa.Function]bool
	escapes map[*ssa.Function]bool // used as a value: callers may be unknown

	callers      map[*ssa.Function][]callSite
	callees      map[*ssa.CallCommon][]*ssa.Function
	closures     map[*ssa.Function][]*ssa.MakeClosure
	captured     map[ssa.Value]bool // locals bound into a closure
	fieldStores  map[*types.Var][]ssa.Value
	globalStores map[*ssa.Global][]ssa.Value
	allocStores  map[ssa.Value][]ssa.Value
	returns      map[*ssa.Function][]*ssa.Return

	fset *token.FileSet
}

func newIndex(fset *token.FileSet, roots []*ssa.Function) *index {
	ix := &index{
		fset:         fset,
		inPkg:        map[*ssa.Function]bool{},
		escapes:      map[*ssa.Function]bool{},
		callers:      map[*ssa.Function][]callSite{},
		callees:      map[*ssa.CallCommon][]*ssa.Function{},
		closures:     map[*ssa.Function][]*ssa.MakeClosure{},
		captured:     map[ssa.Value]bool{},
		fieldStores:  map[*types.Var][]ssa.Value{},
		globalStores: map[*ssa.Global][]ssa.Value{},
		allocStores:  map[ssa.Value][]ssa.Value{},
		returns:      map[*ssa.Function][]*ssa.Return{},
	}
	for _, f := range roots {
		ix.add(f)
	}
	// ix.funcs grows while scanning: functions referenced by the code
	// (wrappers, instances) are analyzed too.
	for i := 0; i < len(ix.funcs); i++ {
		ix.scan(ix.funcs[i])
	}
	ix.resolveDynamicCalls()
	return ix
}

// inTestFile reports whether pos is in a _test.go file. Test files are part
// of the package when a driver analyzes it for testing.
func inTestFile(fset *token.FileSet, pos token.Pos) bool {
	return pos.IsValid() && strings.HasSuffix(fset.Position(pos).Filename, "_test.go")
}

func (ix *index) add(f *ssa.Function) {
	if f == nil || f.Blocks == nil || ix.inPkg[f] || inTestFile(ix.fset, f.Pos()) {
		return
	}
	ix.inPkg[f] = true
	ix.funcs = append(ix.funcs, f)
	for _, anon := range f.AnonFuncs {
		ix.add(anon)
	}
}

func (ix *index) scan(f *ssa.Function) {
	var ops []*ssa.Value
	for _, b := range f.Blocks {
		for _, instr := range b.Instrs {
			if inTestFile(ix.fset, instr.Pos()) { // the package initializer
				continue
			}
			switch in := instr.(type) {
			case *ssa.Store:
				ix.addStore(in.Addr, in.Val)
			case *ssa.Return:
				ix.returns[f] = append(ix.returns[f], in)
			case *ssa.MakeClosure:
				fn := in.Fn.(*ssa.Function)
				ix.add(fn)
				ix.closures[fn] = append(ix.closures[fn], in)
				for _, b := range in.Bindings {
					if a, ok := b.(*ssa.Alloc); ok {
						ix.captured[a] = true
					}
				}
				if !onlyCalled(in) {
					ix.escapes[fn] = true
				}
			}
			if c, ok := instr.(ssa.CallInstruction); ok {
				if callee := c.Common().StaticCallee(); callee != nil {
					ix.add(callee)
					ix.callees[c.Common()] = []*ssa.Function{callee}
					ix.callers[callee] = append(ix.callers[callee], callSite{f, c})
				}
			}
			ops = instr.Operands(ops[:0])
			for i, op := range ops {
				fn, ok := (*op).(*ssa.Function)
				if !ok {
					continue
				}
				ix.add(fn)
				if c, ok := instr.(ssa.CallInstruction); ok && i == 0 && !c.Common().IsInvoke() {
					continue // the callee of a static call
				}
				if _, ok := instr.(*ssa.MakeClosure); ok && i == 0 {
					continue // handled above
				}
				ix.escapes[fn] = true
			}
		}
	}
}

// onlyCalled reports whether a closure value is only ever called directly.
func onlyCalled(mc *ssa.MakeClosure) bool {
	refs := mc.Referrers()
	if refs == nil {
		return false
	}
	for _, r := range *refs {
		c, ok := r.(ssa.CallInstruction)
		if !ok || c.Common().IsInvoke() || c.Common().Value != mc {
			return false
		}
	}
	return true
}

func (ix *index) addStore(addr, val ssa.Value) {
	switch a := addr.(type) {
	case *ssa.FieldAddr:
		if f := fieldVar(a.X.Type(), a.Field); f != nil {
			ix.fieldStores[f] = append(ix.fieldStores[f], val)
		}
	case *ssa.Global:
		ix.globalStores[a] = append(ix.globalStores[a], val)
	case *ssa.Alloc:
		ix.allocStores[a] = append(ix.allocStores[a], val)
	}
}

// resolveDynamicCalls finds the possible callees of calls through func
// values: closures, method values, and funcs stored in fields, globals or
// locals of the package. Values assigned only outside the package are
// unknown and yield no callee.
func (ix *index) resolveDynamicCalls() {
	for _, f := range ix.funcs {
		for _, b := range f.Blocks {
			for _, instr := range b.Instrs {
				c, ok := instr.(ssa.CallInstruction)
				if !ok {
					continue
				}
				cc := c.Common()
				if cc.IsInvoke() || cc.StaticCallee() != nil {
					continue
				}
				if _, ok := cc.Value.(*ssa.Builtin); ok {
					continue
				}
				fns := ix.funcsOf(cc.Value, map[ssa.Value]bool{})
				ix.callees[cc] = fns
				for _, fn := range fns {
					if ix.inPkg[fn] {
						ix.callers[fn] = append(ix.callers[fn], callSite{f, c})
					}
				}
			}
		}
	}
}

// funcsOf returns the functions a func value may hold.
func (ix *index) funcsOf(v ssa.Value, seen map[ssa.Value]bool) []*ssa.Function {
	if seen[v] {
		return nil
	}
	seen[v] = true
	switch v := v.(type) {
	case *ssa.Function:
		return []*ssa.Function{v}
	case *ssa.MakeClosure:
		return []*ssa.Function{v.Fn.(*ssa.Function)}
	case *ssa.Phi:
		var out []*ssa.Function
		for _, e := range v.Edges {
			out = appendNew(out, ix.funcsOf(e, seen)...)
		}
		return out
	case *ssa.ChangeType:
		return ix.funcsOf(v.X, seen)
	case *ssa.MakeInterface:
		return ix.funcsOf(v.X, seen)
	case *ssa.TypeAssert:
		return ix.funcsOf(v.X, seen)
	case *ssa.Extract:
		return ix.funcsOfResult(v.Tuple, v.Index, seen)
	case *ssa.Call:
		return ix.funcsOfResult(v, 0, seen)
	case *ssa.UnOp:
		return ix.funcsLoaded(v.X, seen)
	case *ssa.Field:
		return ix.funcsStored(ix.fieldStores[fieldVar(v.X.Type(), v.Field)], seen)
	case *ssa.Parameter:
		var out []*ssa.Function
		for _, site := range ix.paramArgs(v) {
			out = appendNew(out, ix.funcsOf(site, seen)...)
		}
		return out
	case *ssa.FreeVar:
		var out []*ssa.Function
		for _, b := range ix.bindings(v) {
			out = appendNew(out, ix.funcsOf(b, seen)...)
		}
		return out
	}
	return nil
}

// funcsLoaded returns the functions stored at the location ptr points to.
func (ix *index) funcsLoaded(ptr ssa.Value, seen map[ssa.Value]bool) []*ssa.Function {
	switch p := ptr.(type) {
	case *ssa.FieldAddr:
		return ix.funcsStored(ix.fieldStores[fieldVar(p.X.Type(), p.Field)], seen)
	case *ssa.Global:
		return ix.funcsStored(ix.globalStores[p], seen)
	case *ssa.Alloc:
		return ix.funcsStored(ix.allocStores[p], seen)
	case *ssa.FreeVar:
		var out []*ssa.Function
		for _, b := range ix.bindings(p) {
			out = appendNew(out, ix.funcsLoaded(b, seen)...)
		}
		return out
	case *ssa.Phi:
		var out []*ssa.Function
		for _, e := range p.Edges {
			out = appendNew(out, ix.funcsLoaded(e, seen)...)
		}
		return out
	}
	return nil
}

func (ix *index) funcsStored(vals []ssa.Value, seen map[ssa.Value]bool) []*ssa.Function {
	var out []*ssa.Function
	for _, v := range vals {
		out = appendNew(out, ix.funcsOf(v, seen)...)
	}
	return out
}

func (ix *index) funcsOfResult(call ssa.Value, i int, seen map[ssa.Value]bool) []*ssa.Function {
	c, ok := call.(*ssa.Call)
	if !ok {
		return nil
	}
	callee := c.Call.StaticCallee()
	if callee == nil || !ix.inPkg[callee] {
		return nil
	}
	var out []*ssa.Function
	for _, r := range ix.returns[callee] {
		if i < len(r.Results) {
			out = appendNew(out, ix.funcsOf(r.Results[i], seen)...)
		}
	}
	return out
}

// paramArgs returns the arguments passed to parameter p at the call sites
// of its function in the package.
func (ix *index) paramArgs(p *ssa.Parameter) []ssa.Value {
	fn := p.Parent()
	i := paramIndex(p)
	var out []ssa.Value
	for _, site := range ix.callers[fn] {
		args := site.instr.Common().Args
		if i < len(args) {
			out = append(out, args[i])
		}
	}
	return out
}

// bindings returns the values bound to free variable v by the closures of
// the package.
func (ix *index) bindings(v *ssa.FreeVar) []ssa.Value {
	fn := v.Parent()
	i := freeVarIndex(v)
	var out []ssa.Value
	for _, mc := range ix.closures[fn] {
		if i < len(mc.Bindings) {
			out = append(out, mc.Bindings[i])
		}
	}
	return out
}

// unknownCallers reports whether fn may be called from outside the
// package's visible call sites: it is exported, or used as a value.
func (ix *index) unknownCallers(fn *ssa.Function) bool {
	if ix.escapes[fn] || fn.Synthetic != "" {
		return true
	}
	obj := fn.Object()
	return obj != nil && obj.Exported()
}

// sccs returns the strongly connected components of the call graph, with
// callees before their callers.
func (ix *index) sccs() [][]*ssa.Function {
	var (
		out     [][]*ssa.Function
		stack   []*ssa.Function
		onStack = map[*ssa.Function]bool{}
		num     = map[*ssa.Function]int{}
		low     = map[*ssa.Function]int{}
		next    = 1
	)
	var visit func(f *ssa.Function)
	visit = func(f *ssa.Function) {
		num[f], low[f] = next, next
		next++
		stack = append(stack, f)
		onStack[f] = true
		for _, b := range f.Blocks {
			for _, instr := range b.Instrs {
				c, ok := instr.(ssa.CallInstruction)
				if !ok {
					continue
				}
				for _, g := range ix.callees[c.Common()] {
					if !ix.inPkg[g] {
						continue
					}
					if num[g] == 0 {
						visit(g)
						low[f] = min(low[f], low[g])
					} else if onStack[g] {
						low[f] = min(low[f], num[g])
					}
				}
			}
		}
		if low[f] == num[f] {
			var scc []*ssa.Function
			for {
				g := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[g] = false
				scc = append(scc, g)
				if g == f {
					break
				}
			}
			out = append(out, scc)
		}
	}
	for _, f := range ix.funcs {
		if num[f] == 0 {
			visit(f)
		}
	}
	return out
}

func paramIndex(p *ssa.Parameter) int {
	for i, q := range p.Parent().Params {
		if q == p {
			return i
		}
	}
	return -1
}

func freeVarIndex(v *ssa.FreeVar) int {
	for i, q := range v.Parent().FreeVars {
		if q == v {
			return i
		}
	}
	return -1
}

// fieldVar returns field i of the struct type t (or the struct t points
// to), as declared on the generic type.
func fieldVar(t types.Type, i int) *types.Var {
	t = types.Unalias(t)
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	s, ok := t.Underlying().(*types.Struct)
	if !ok || i >= s.NumFields() {
		return nil
	}
	return s.Field(i).Origin()
}

func appendNew[T comparable](out []T, xs ...T) []T {
	for _, x := range xs {
		found := false
		for _, y := range out {
			if x == y {
				found = true
				break
			}
		}
		if !found {
			out = append(out, x)
		}
	}
	return out
}
