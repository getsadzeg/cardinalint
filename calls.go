package cardinalint

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// A sinkSite is a call that takes metric label values.
type sinkSite struct {
	instr  ssa.CallInstruction
	labels set
	// helper names the function of another package that holds the
	// sink, when the call is into such a helper.
	helper string
}

// call computes the results of a call and records its effects: values
// passed to functions of the package, writes into buffers, and sinks.
func (a *state) call(fr *frame, instr ssa.CallInstruction) {
	cc := instr.Common()
	results := make([]set, cc.Signature().Results().Len())
	switch {
	case isBuiltin(cc):
		a.builtin(fr, instr.Block(), cc, results)
	case cc.IsInvoke():
		a.tableSink(fr, instr, cc.Method)
		a.external(fr, instr, cc.Method, results)
	default:
		for _, callee := range a.ix.callees[cc] {
			obj := calleeObject(callee)
			a.tableSink(fr, instr, obj)
			if a.ix.inPkg[callee] {
				a.internal(fr, instr, callee, results)
			} else {
				a.external(fr, instr, obj, results)
			}
		}
	}
	v := instr.Value()
	if v == nil {
		return
	}
	if tup, ok := v.Type().(*types.Tuple); ok {
		a.setTuple(fr, v, a.filterTuple(tup, results))
	} else if len(results) == 1 {
		a.setVal(fr, v, results[0])
	}
}

// tableSink records the call as a sink when the function or method it
// calls is a declared sink.
func (a *state) tableSink(fr *frame, instr ssa.CallInstruction, obj *types.Func) {
	blk := instr.Block()
	m, ok := funcMember(obj)
	if !ok {
		return
	}
	rule, ok := a.reg.sinks[m]
	if !ok {
		return
	}
	ops := operands(instr.Common())
	var labels set
	for i := rule.from; i < len(ops); i++ {
		labels = union(labels, a.use(fr, ops[i], blk))
	}
	a.addSink(instr, labels, "")
}

func isBuiltin(cc *ssa.CallCommon) bool {
	_, ok := cc.Value.(*ssa.Builtin)
	return ok
}

func (a *state) builtin(fr *frame, blk *ssa.BasicBlock, cc *ssa.CallCommon, results []set) {
	switch cc.Value.(*ssa.Builtin).Name() {
	case "append", "min", "max":
		var s set
		for _, arg := range cc.Args {
			s = union(s, a.use(fr, arg, blk))
		}
		results[0] = s
	case "copy":
		a.store(fr, cc.Args[0], a.use(fr, cc.Args[1], blk))
	}
}

// internal applies the summary of a function of the package at a call,
// and records the arguments as values of its parameters.
func (a *state) internal(fr *frame, instr ssa.CallInstruction, callee *ssa.Function, results []set) {
	blk, args := instr.Block(), instr.Common().Args
	for i, arg := range args {
		if i < len(callee.Params) {
			a.flowInto(instr, atom{kind: atomParam, fn: callee, idx: i}, a.use(fr, arg, blk))
		}
	}
	for i, s := range a.summaries[callee] {
		if i < len(results) {
			results[i] = union(results[i], a.subst(fr, blk, callee, s, args))
		}
	}
	for i, s := range a.stores[callee] {
		if i < len(args) && len(s) > 0 {
			a.store(fr, args[i], a.subst(fr, blk, callee, s, args))
		}
	}
}

// subst rewrites a callee's summary atoms into the caller's frame: its
// parameters become the arguments of this call.
func (a *state) subst(fr *frame, blk *ssa.BasicBlock, callee *ssa.Function, s set, args []ssa.Value) set {
	var out set
	for _, id := range s {
		at := a.atoms.get(id)
		switch {
		case at.kind == atomParam && at.fn == callee:
			if at.idx < len(args) {
				out = union(out, a.use(fr, args[at.idx], blk))
			}
		case at.kind == atomCondSource && at.fn == callee:
			if at.idx < len(args) {
				out = union(out, a.requestSource(fr.fn, args[at.idx], at.src))
			}
		default:
			out = union(out, set{id})
		}
	}
	return out
}

// external applies the model of a function or method of another package:
// a table rule when it is modeled, its exported facts otherwise.
func (a *state) external(fr *frame, instr ssa.CallInstruction, obj *types.Func, results []set) {
	blk := instr.Block()
	m, ok := funcMember(obj)
	if !ok {
		return
	}
	cc := instr.Common()
	ops := operands(cc)
	if rule, ok := a.reg.sources[m]; ok {
		if rule.when != nil && !rule.when(a.ix, fr.fn) {
			return
		}
		src := a.ruleSource(rule, fr.fn, cc.Pos())
		var s set
		switch {
		case rule.base == noBase:
			s = a.atoms.one(atom{kind: atomSource, src: src})
		case rule.base < len(ops):
			s = a.requestSource(fr.fn, ops[rule.base], src)
		}
		for i := range results {
			results[i] = union(results[i], s)
		}
		return
	}
	if rule, ok := a.reg.transforms[m]; ok || a.reg.transformPkgs[m.pkg] {
		if !ok {
			rule = transformRule{dest: -1}
		}
		var s set
		for i, op := range ops {
			if i != rule.dest {
				s = union(s, a.use(fr, op, blk))
			}
		}
		for i := range results {
			results[i] = union(results[i], s)
		}
		if rule.dest >= 0 && rule.dest < len(ops) {
			a.store(fr, ops[rule.dest], s)
		}
		return
	}
	if a.reg.modeled(m) || cc.IsInvoke() {
		return
	}
	fact := a.importFact(obj)
	if fact == nil {
		return
	}
	via := displayName(obj)
	for i, r := range fact.Results {
		if i < len(results) {
			results[i] = union(results[i], a.factValue(fr, blk, cc, ops, r, via))
		}
	}
	for _, st := range fact.Stores {
		if st.Param < len(ops) {
			a.store(fr, ops[st.Param], a.factValue(fr, blk, cc, ops, st.Value, via))
		}
	}
	if len(fact.SinkParams) > 0 {
		var labels set
		for _, p := range fact.SinkParams {
			if p < len(ops) {
				labels = union(labels, a.use(fr, ops[p], blk))
			}
		}
		a.addSink(instr, labels, via)
	}
}

// factValue returns the atoms a value described by a fact of a callee
// holds at a call with operands ops.
func (a *state) factValue(fr *frame, blk *ssa.BasicBlock, cc *ssa.CallCommon, ops []ssa.Value, r resultFact, via string) set {
	var out set
	for _, p := range r.Params {
		if p < len(ops) {
			out = union(out, a.use(fr, ops[p], blk))
		}
	}
	for _, fs := range r.Sources {
		src := a.atoms.source(source{desc: fs.Desc, expr: fs.Expr, via: via, pos: cc.Pos()})
		switch {
		case fs.Param < 0:
			out = union(out, a.atoms.one(atom{kind: atomSource, src: src}))
		case fs.Param < len(ops):
			out = union(out, a.requestSource(fr.fn, ops[fs.Param], src))
		}
	}
	return out
}

func (a *state) addSink(instr ssa.CallInstruction, labels set, helper string) {
	s := a.sinks[instr]
	if s == nil {
		s = &sinkSite{instr: instr, helper: helper}
		a.sinks[instr] = s
		a.sinkOrder = append(a.sinkOrder, s)
	}
	s.labels = union(s.labels, labels)
}

func (a *state) importFact(obj *types.Func) *funcFact {
	if f, ok := a.facts[obj]; ok {
		return f
	}
	f := new(funcFact)
	if !a.pass.ImportObjectFact(obj, f) {
		f = nil
	}
	a.facts[obj] = f
	return f
}

// displayName names a function for messages: pkg.Func or pkg.Type.Method.
func displayName(f *types.Func) string {
	name := f.Name()
	if sig, ok := f.Type().(*types.Signature); ok && sig.Recv() != nil {
		if n := namedOf(sig.Recv().Type()); n != nil {
			name = n.Obj().Name() + "." + name
		}
	}
	if f.Pkg() != nil {
		name = f.Pkg().Name() + "." + name
	}
	return name
}
