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

// A reqWalker finds where request objects come from, walking SSA values
// backwards through the package. Parameters of stop are left unresolved:
// their origin is decided at each call site.
type reqWalker struct {
	a    *state
	stop *ssa.Function
	seen map[ssa.Value]bool
}

type reqKey struct {
	v    ssa.Value
	stop *ssa.Function
}

// requestOrigin returns the origin of request object v (a zero origin when
// v is not a request object), leaving the parameters of stop unresolved.
func (a *state) requestOrigin(v ssa.Value, stop *ssa.Function) reqOrigin {
	k := reqKey{v, stop}
	if o, ok := a.reqMemo[k]; ok {
		return o
	}
	w := &reqWalker{a: a, stop: stop, seen: map[ssa.Value]bool{}}
	o := w.walk(v)
	o.cycle = false
	a.reqMemo[k] = o
	return o
}

// requestSource returns the atoms for a source read from request object
// base in function fn: client-controlled when base may be incoming, and
// conditional when that depends on a request parameter of fn.
func (a *state) requestSource(fn *ssa.Function, base ssa.Value, src *source) set {
	o := a.requestOrigin(base, fn)
	in := o.in
	var own []*ssa.Parameter
	for _, p := range o.params {
		if p.Parent() == fn {
			own = append(own, p)
		} else if a.isRequestType(p.Type()) {
			in = true
		}
	}
	if in {
		return a.atoms.one(atom{kind: atomSource, src: src})
	}
	var out set
	for _, p := range own {
		out = union(out, a.atoms.one(atom{kind: atomCondSource, fn: fn, idx: paramIndex(p), src: src}))
	}
	return out
}

// paramIncoming reports whether parameter i of fn may be an incoming
// request object, given its callers in the package. A request parameter
// whose callers may be outside the package is incoming.
func (a *state) paramIncoming(fn *ssa.Function, i int) bool {
	if i < 0 || i >= len(fn.Params) {
		return false
	}
	o := a.requestOrigin(fn.Params[i], nil)
	if o.in {
		return true
	}
	for _, p := range o.params {
		if a.isRequestType(p.Type()) {
			return true
		}
	}
	return false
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

func (w *reqWalker) walk(v ssa.Value) reqOrigin {
	a := w.a
	if w.seen[v] {
		return reqOrigin{cycle: true}
	}
	w.seen[v] = true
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
		if fn == w.stop {
			return reqOrigin{params: []*ssa.Parameter{v}}
		}
		for _, arg := range a.ix.paramArgs(v) {
			o.add(w.walk(arg))
		}
		if a.ix.unknownCallers(fn) {
			o.params = appendNew(o.params, v)
		}
	case *ssa.FreeVar:
		for _, b := range a.ix.bindings(v) {
			o.add(w.walk(b))
		}
	case *ssa.Phi:
		for _, e := range v.Edges {
			o.add(w.walk(e))
		}
	case *ssa.ChangeType:
		o = w.walk(v.X)
	case *ssa.MakeInterface:
		o = w.walk(v.X)
	case *ssa.TypeAssert:
		o = w.walk(v.X)
	case *ssa.ChangeInterface:
		o = w.walk(v.X)
	case *ssa.Extract:
		o = w.callResult(v.Tuple, v.Index)
	case *ssa.Call:
		o = w.callResult(v, 0)
	case *ssa.UnOp:
		o = w.load(v.X)
	case *ssa.Field:
		o = w.field(v.X, v.Field)
	case *ssa.FieldAddr:
		// A pointer to a field of a request object (&ctx.Request.Header,
		// the receiver of a pointer method) points to that field's value.
		o = w.field(v.X, v.Field)
	case *ssa.IndexAddr:
		// An element of a request container (gin.Params) belongs to
		// the same request.
		if a.requestObjectType(v.X.Type()) {
			o = w.walk(v.X)
		}
	case *ssa.Alloc:
		// A request built by the program (&http.Request{...},
		// new(http.Request)) is outgoing, unless an existing request
		// is copied into it.
		for _, s := range a.ix.allocStores[v] {
			o.add(w.walk(s))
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

func (w *reqWalker) load(ptr ssa.Value) reqOrigin {
	a := w.a
	var o reqOrigin
	switch p := ptr.(type) {
	case *ssa.FieldAddr:
		return w.field(p.X, p.Field)
	case *ssa.IndexAddr:
		return w.walk(p)
	case *ssa.Global:
		for _, s := range a.ix.globalStores[p] {
			o.add(w.walk(s))
		}
	case *ssa.Alloc:
		for _, s := range a.ix.allocStores[p] {
			o.add(w.walk(s))
		}
	case *ssa.FreeVar:
		for _, b := range a.ix.bindings(p) {
			o.add(w.load(b))
		}
	case *ssa.Phi:
		for _, e := range p.Edges {
			o.add(w.load(e))
		}
	}
	return o
}

// field returns the origin of field i of struct x (or of the struct x
// points to).
func (w *reqWalker) field(x ssa.Value, i int) reqOrigin {
	a := w.a
	f := fieldVar(x.Type(), i)
	if f == nil {
		return reqOrigin{}
	}
	if m, ok := fieldMember(x.Type(), f); ok {
		if rule, ok := a.reg.requests[m]; ok {
			return w.rule(rule, []ssa.Value{x})
		}
	}
	var o reqOrigin
	for _, s := range a.ix.fieldStores[f] {
		o.add(w.walk(s))
	}
	return o
}

func (w *reqWalker) rule(rule requestRule, ops []ssa.Value) reqOrigin {
	switch {
	case rule.outgoing:
		return reqOrigin{out: true}
	case rule.base == noBase:
		return reqOrigin{in: true}
	case rule.base < len(ops):
		return w.walk(ops[rule.base])
	}
	return reqOrigin{}
}

// callResult returns the origin of result i of a call.
func (w *reqWalker) callResult(v ssa.Value, i int) reqOrigin {
	a := w.a
	call, ok := v.(*ssa.Call)
	if !ok {
		return reqOrigin{}
	}
	cc := &call.Call
	ops := operands(cc)
	if cc.IsInvoke() {
		if m, ok := funcMember(cc.Method); ok {
			if rule, ok := a.reg.requests[m]; ok {
				return w.rule(rule, ops)
			}
		}
		return reqOrigin{}
	}
	var o reqOrigin
	for _, callee := range a.ix.callees[cc] {
		if a.ix.inPkg[callee] {
			for _, r := range a.ix.returns[callee] {
				if i < len(r.Results) {
					o.add(w.walk(r.Results[i]))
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
			o.add(w.rule(rule, ops))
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
					o.add(w.walk(ops[p]))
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
