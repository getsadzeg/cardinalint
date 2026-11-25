package cardinalint

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// reqOrigin is where a request object may come from.
type reqOrigin struct {
	in, out bool
	// params are request parameters of functions that may have callers
	// outside the package's visible call sites; whether they are incoming
	// depends on those callers.
	params []*ssa.Parameter
	// cycle marks a walk that came back to a value already being visited.
	cycle bool
}

func (o reqOrigin) empty() bool { return !o.in && !o.out && len(o.params) == 0 && !o.cycle }

func (o *reqOrigin) add(p reqOrigin) {
	o.in = o.in || p.in
	o.out = o.out || p.out
	o.cycle = o.cycle || p.cycle
	o.params = appendNew(o.params, p.params...)
}

// requestOrigin returns the origin of request object v, or a zero origin
// when v is not a request object.
func (a *state) requestOrigin(v ssa.Value) reqOrigin {
	if o, ok := a.reqMemo[v]; ok {
		return o
	}
	o := a.reqWalk(v, map[ssa.Value]bool{})
	o.cycle = false
	a.reqMemo[v] = o
	return o
}

// requestSource returns the atoms for a source read from request object
// base in function fn: client-controlled when base is incoming, and
// conditional on fn's own request parameters when only fn's (unknown)
// callers decide.
func (a *state) requestSource(fn *ssa.Function, base ssa.Value, src *source) set {
	o := a.requestOrigin(base)
	var params []*ssa.Parameter
	in := o.in
	for _, p := range o.params {
		if p.Parent() == fn {
			params = append(params, p)
		} else {
			// A request parameter of an enclosing function, captured
			// by a closure: its callers are not this closure's.
			in = true
		}
	}
	if in {
		return a.atoms.one(atom{kind: atomSource, src: src})
	}
	var out set
	for _, p := range params {
		out = union(out, a.atoms.one(atom{
			kind:      atomCondSource,
			fn:        fn,
			idx:       paramIndex(p),
			src:       src,
			defaultIn: a.isRequestType(p.Type()),
		}))
	}
	return out
}

func (a *state) isRequestType(t types.Type) bool {
	m, ok := typeMember(t)
	return ok && a.reg.requestTypes[m]
}

// requestObjectType reports whether values of type t may be request
// objects (see registry.objectTypes).
func (a *state) requestObjectType(t types.Type) bool {
	m, ok := typeMember(t)
	return ok && a.reg.objects[m]
}

func (a *state) reqWalk(v ssa.Value, seen map[ssa.Value]bool) reqOrigin {
	if seen[v] {
		return reqOrigin{cycle: true}
	}
	seen[v] = true
	if m, ok := typeMember(v.Type()); ok && a.reg.incomingTypes[m] {
		return reqOrigin{in: true}
	}
	var o reqOrigin
	switch v := v.(type) {
	case *ssa.Parameter:
		fn := v.Parent()
		if a.outgoingCallback(fn) {
			return reqOrigin{out: true}
		}
		for _, arg := range a.ix.paramArgs(v) {
			o.add(a.reqWalk(arg, seen))
		}
		if a.ix.unknownCallers(fn) {
			o.params = appendNew(o.params, v)
		}
	case *ssa.FreeVar:
		for _, b := range a.ix.bindings(v) {
			o.add(a.reqWalk(b, seen))
		}
	case *ssa.Phi:
		for _, e := range v.Edges {
			o.add(a.reqWalk(e, seen))
		}
	case *ssa.ChangeType:
		o = a.reqWalk(v.X, seen)
	case *ssa.MakeInterface:
		o = a.reqWalk(v.X, seen)
	case *ssa.TypeAssert:
		o = a.reqWalk(v.X, seen)
	case *ssa.ChangeInterface:
		o = a.reqWalk(v.X, seen)
	case *ssa.Extract:
		o = a.reqCallResult(v.Tuple, v.Index, seen)
	case *ssa.Call:
		o = a.reqCallResult(v, 0, seen)
	case *ssa.UnOp:
		o = a.reqLoad(v.X, seen)
	case *ssa.Field:
		o = a.reqField(v.X, v.Field, seen)
	case *ssa.Alloc:
		// A request built by the program (&http.Request{...},
		// new(http.Request)) is outgoing, unless an existing request
		// is copied into it.
		for _, s := range a.ix.allocStores[v] {
			o.add(a.reqWalk(s, seen))
		}
		if o.empty() && a.isRequestType(v.Type()) {
			o.out = true
		}
	}
	if o.empty() && a.isRequestType(v.Type()) {
		// A request whose origin is unknown is incoming.
		o.in = true
	}
	return o
}

func (a *state) reqLoad(ptr ssa.Value, seen map[ssa.Value]bool) reqOrigin {
	var o reqOrigin
	switch p := ptr.(type) {
	case *ssa.FieldAddr:
		return a.reqField(p.X, p.Field, seen)
	case *ssa.Global:
		for _, s := range a.ix.globalStores[p] {
			o.add(a.reqWalk(s, seen))
		}
	case *ssa.Alloc:
		for _, s := range a.ix.allocStores[p] {
			o.add(a.reqWalk(s, seen))
		}
	case *ssa.FreeVar:
		for _, b := range a.ix.bindings(p) {
			o.add(a.reqLoad(b, seen))
		}
	case *ssa.Phi:
		for _, e := range p.Edges {
			o.add(a.reqLoad(e, seen))
		}
	}
	return o
}

// reqField returns the origin of field i of struct x (or of the struct x
// points to).
func (a *state) reqField(x ssa.Value, i int, seen map[ssa.Value]bool) reqOrigin {
	f := fieldVar(x.Type(), i)
	if f == nil {
		return reqOrigin{}
	}
	if m, ok := fieldMember(x.Type(), f); ok {
		if rule, ok := a.reg.requests[m]; ok {
			return a.reqRule(rule, []ssa.Value{x}, seen)
		}
	}
	var o reqOrigin
	for _, s := range a.ix.fieldStores[f] {
		o.add(a.reqWalk(s, seen))
	}
	return o
}

func (a *state) reqRule(rule requestRule, ops []ssa.Value, seen map[ssa.Value]bool) reqOrigin {
	switch {
	case rule.outgoing:
		return reqOrigin{out: true}
	case rule.base == noBase:
		return reqOrigin{in: true}
	case rule.base < len(ops):
		return a.reqWalk(ops[rule.base], seen)
	}
	return reqOrigin{}
}

// reqCallResult returns the origin of result i of a call.
func (a *state) reqCallResult(v ssa.Value, i int, seen map[ssa.Value]bool) reqOrigin {
	call, ok := v.(*ssa.Call)
	if !ok {
		return reqOrigin{}
	}
	cc := &call.Call
	ops := operands(cc)
	if cc.IsInvoke() {
		if m, ok := funcMember(cc.Method); ok {
			if rule, ok := a.reg.requests[m]; ok {
				return a.reqRule(rule, ops, seen)
			}
		}
		return reqOrigin{}
	}
	var o reqOrigin
	for _, callee := range a.ix.callees[cc] {
		if a.ix.inPkg[callee] {
			for _, r := range a.ix.returns[callee] {
				if i < len(r.Results) {
					o.add(a.reqWalk(r.Results[i], seen))
				}
			}
			continue
		}
		obj := calleeObject(callee)
		m, ok := funcMember(obj)
		if !ok {
			continue
		}
		if rule, ok := a.reg.requests[m]; ok {
			o.add(a.reqRule(rule, ops, seen))
			continue
		}
		if a.reg.modeled(m) {
			continue
		}
		if f := a.importFact(obj); f != nil && i < len(f.Results) {
			r := f.Results[i]
			o.in = o.in || r.ReqIn
			o.out = o.out || r.ReqOut
			for _, p := range r.ReqParams {
				if p < len(ops) {
					o.add(a.reqWalk(ops[p], seen))
				}
			}
		}
	}
	return o
}

// outgoingCallback reports whether fn has the signature of a callback that
// receives outgoing requests (http.RoundTripper.RoundTrip).
func (a *state) outgoingCallback(fn *ssa.Function) bool {
	for _, m := range a.reg.outgoingCallbacks {
		if sig := a.lookupMethodSig(m); sig != nil && types.Identical(fn.Signature, sig) {
			return true
		}
	}
	return false
}

// lookupMethodSig returns the signature of an interface method of a
// package imported (directly or not) by the analyzed package.
func (a *state) lookupMethodSig(m member) *types.Signature {
	if sig, ok := a.methodSigs[m]; ok {
		return sig
	}
	var sig *types.Signature
	if pkg := a.imported(m.pkg); pkg != nil {
		if tn, ok := pkg.Scope().Lookup(m.typ).(*types.TypeName); ok {
			if iface, ok := tn.Type().Underlying().(*types.Interface); ok {
				for i := 0; i < iface.NumMethods(); i++ {
					if f := iface.Method(i); f.Name() == m.name {
						sig = f.Type().(*types.Signature)
					}
				}
			}
		}
	}
	a.methodSigs[m] = sig
	return sig
}

// imported returns the package with the given path among the analyzed
// package and its transitive imports.
func (a *state) imported(path string) *types.Package {
	if a.pkgs == nil {
		a.pkgs = map[string]*types.Package{}
		var add func(p *types.Package)
		add = func(p *types.Package) {
			if a.pkgs[p.Path()] != nil {
				return
			}
			a.pkgs[p.Path()] = p
			for _, q := range p.Imports() {
				add(q)
			}
		}
		add(a.pass.Pkg)
	}
	return a.pkgs[path]
}

// operands returns the operands of a call as the tables count them: the
// receiver first for a method, then the arguments.
func operands(cc *ssa.CallCommon) []ssa.Value {
	if cc.IsInvoke() {
		return append([]ssa.Value{cc.Value}, cc.Args...)
	}
	return cc.Args
}

// calleeObject returns the declared function of a callee, through
// generic instantiation.
func calleeObject(fn *ssa.Function) *types.Func {
	if o := fn.Origin(); o != nil {
		fn = o
	}
	f, _ := fn.Object().(*types.Func)
	return f
}
