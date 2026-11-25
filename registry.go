package cardinalint

import (
	"go/types"
	"maps"

	"golang.org/x/tools/go/ssa"
)

// A member names a declared API: a package-level function, a method, or a
// struct field. Methods of interfaces are members too, so a modeled
// interface method (echo.Context.Request) matches invoke calls.
type member struct {
	pkg  string // import path of the declaring package
	typ  string // receiver or struct type name; "" for package-level functions
	name string
}

func fn(pkg, name string) member          { return member{pkg: pkg, name: name} }
func method(pkg, typ, name string) member { return member{pkg: pkg, typ: typ, name: name} }
func field(pkg, typ, name string) member  { return member{pkg: pkg, typ: typ, name: name} }
func typeName(pkg, name string) member    { return member{pkg: pkg, name: name} }
func (m member) String() string           { return m.pkg + "." + joinNonEmpty(m.typ, m.name) }
func joinNonEmpty(a, b string) string {
	if a == "" {
		return b
	}
	return a + "." + b
}

// Operand indices in the tables below count the receiver of a method (or
// the struct of a field) as operand 0, followed by the declared
// parameters. For a package-level function, operand 0 is its first
// parameter.

// noBase marks a rule that does not depend on a request object: its
// result is client-controlled (or an incoming request) unconditionally.
const noBase = -1

// A sourceRule makes the result of a call, or a loaded field, hold
// client-controlled data when operand base is an incoming request object.
type sourceRule struct {
	m    member
	desc string // what the value is, e.g. "request URL path"
	base int    // operand holding the request object, or noBase
	// when, if set, limits the rule to some functions of the package
	// (fiber's Route().Path is a source only in the app's ErrorHandler);
	// elsewhere the member is bounded. The index tells which funcs are
	// stored where.
	when func(ix *index, fn *ssa.Function) bool
	// unless, if set, bounds the value on the paths of the reading
	// function where the guard's error condition is ruled out.
	unless *statusGuard
}

// A requestRule makes the result of a call, or a loaded field, a request
// object: incoming or outgoing as operand base is, or outgoing.
type requestRule struct {
	m        member
	base     int  // operand the result is derived from, or noBase
	outgoing bool // the result is an outgoing (client) request object
}

// A transformRule keeps client-controlled data flowing through a call: the
// results carry every operand. When dest >= 0, the call also writes the
// other operands into operand dest (a writer or buffer).
type transformRule struct {
	m    member
	dest int
}

// A sinkRule makes a call a metric label sink: operands from index from on
// (the variadic slice included) are label values. For a method the
// receiver is operand 0, so a wrapper whose declared parameter i starts
// the labels has from = i+1.
type sinkRule struct {
	m    member
	from int
}

// A model is the declarative description of one library: which of its
// APIs yield client-controlled values, which yield request objects, which
// are bounded (route templates and the like), which keep data flowing, and
// which take metric labels. Supporting another framework or metrics
// library means adding a model to models.
type model struct {
	// incomingTypes are named types whose values always belong to an
	// incoming request (a server-side request context).
	incomingTypes []member
	// requestTypes are named types whose values are incoming requests
	// unless every origin is an outgoing one.
	requestTypes []member
	// containerSources are named map or slice types whose elements are
	// client-controlled when the value is an incoming request object
	// (indexing or ranging over it yields a source).
	containerSources []sourceRule
	// outgoingCallbacks are interface methods: a function or method with
	// the same signature receives outgoing request objects
	// (http.RoundTripper.RoundTrip).
	outgoingCallbacks []member

	sources    []sourceRule
	requests   []requestRule
	bounded    []member
	transforms []transformRule
	// transformPkgs carry data through every function and method they
	// declare (strings, bytes, ...), unless listed otherwise above.
	transformPkgs []string
	sinks         []sinkRule
	// routeTables return the application's registered routes (fiber's
	// app.GetRoutes()): finitely many values, so a map keyed by them
	// is an allowlist.
	routeTables []member
}

// models lists every modeled library.
var models = []*model{
	&netHTTPModel,
	&prometheusModel,
	&stdlibModel,
	&gorillaModel,
	&chiModel,
	&ginModel,
	&echoV4Model,
	&echoV5Model,
	&fasthttpModel,
	&fiberV2Model,
	&fiberV3Model,
	&fiberUtilsModel,
	&gfModel,
	&grpcMetadataModel,
	&otelModel,
}

// registry is the merged lookup form of models.
type registry struct {
	incomingTypes     map[member]bool
	requestTypes      map[member]bool
	containerSources  map[member]sourceRule
	outgoingCallbacks []member
	sources           map[member]sourceRule
	requests          map[member]requestRule
	bounded           map[member]bool
	transforms        map[member]transformRule
	transformPkgs     map[string]bool
	sinks             map[member]sinkRule
	routeTables       map[member]bool
	objects           map[member]bool // see objectTypes
	pkgs              map[string]bool // packages modeled as a whole
}

func newRegistry(ms []*model) *registry {
	r := &registry{
		incomingTypes:    map[member]bool{},
		requestTypes:     map[member]bool{},
		containerSources: map[member]sourceRule{},
		sources:          map[member]sourceRule{},
		requests:         map[member]requestRule{},
		bounded:          map[member]bool{},
		transforms:       map[member]transformRule{},
		transformPkgs:    map[string]bool{},
		sinks:            map[member]sinkRule{},
		routeTables:      map[member]bool{},
	}
	for _, m := range ms {
		for _, t := range m.incomingTypes {
			r.incomingTypes[t] = true
		}
		for _, t := range m.requestTypes {
			r.requestTypes[t] = true
		}
		for _, s := range m.containerSources {
			r.containerSources[s.m] = s
		}
		r.outgoingCallbacks = append(r.outgoingCallbacks, m.outgoingCallbacks...)
		for _, s := range m.sources {
			r.sources[s.m] = s
		}
		for _, q := range m.requests {
			r.requests[q.m] = q
		}
		for _, b := range m.bounded {
			r.bounded[b] = true
		}
		for _, t := range m.transforms {
			r.transforms[t.m] = t
		}
		for _, p := range m.transformPkgs {
			r.transformPkgs[p] = true
		}
		for _, s := range m.sinks {
			r.sinks[s.m] = s
		}
		for _, t := range m.routeTables {
			r.routeTables[t] = true
		}
	}
	r.objects = r.objectTypes()
	r.pkgs = r.modeledPkgs()
	return r
}

// modeled reports whether the tables describe a function or method, in
// which case it is never followed through analysis facts. A package that
// declares request APIs (request types, sources, request objects, bounded
// members) or string transforms is modeled as a whole: its APIs that no
// table lists are unknown.
func (r *registry) modeled(m member) bool {
	if r.pkgs[m.pkg] {
		return true
	}
	_, sink := r.sinks[m]
	_, transform := r.transforms[m]
	return sink || transform
}

// objectTypes returns the named types whose values can be request
// objects: request and incoming types, header-like containers, and the
// types that declare modeled fields (net/url.URL).
func (r *registry) objectTypes() map[member]bool {
	out := map[member]bool{}
	for t := range r.requestTypes {
		out[t] = true
	}
	for t := range r.incomingTypes {
		out[t] = true
	}
	for t := range r.containerSources {
		out[t] = true
	}
	for m := range r.sources {
		if m.typ != "" {
			out[typeName(m.pkg, m.typ)] = true
		}
	}
	for m := range r.requests {
		if m.typ != "" {
			out[typeName(m.pkg, m.typ)] = true
		}
	}
	return out
}

func (r *registry) modeledPkgs() map[string]bool {
	out := maps.Clone(r.transformPkgs)
	add := func(m member) { out[m.pkg] = true }
	for m := range r.incomingTypes {
		add(m)
	}
	for m := range r.requestTypes {
		add(m)
	}
	for m := range r.containerSources {
		add(m)
	}
	for _, m := range r.outgoingCallbacks {
		add(m)
	}
	for m := range r.sources {
		add(m)
	}
	for m := range r.requests {
		add(m)
	}
	for m := range r.bounded {
		add(m)
	}
	return out
}

// funcMember returns the member naming a function or method.
func funcMember(f *types.Func) (member, bool) {
	if f == nil || f.Pkg() == nil {
		return member{}, false
	}
	f = f.Origin()
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil {
		return member{pkg: f.Pkg().Path(), name: f.Name()}, true
	}
	n := namedOf(sig.Recv().Type())
	if n == nil {
		return member{}, false
	}
	return member{pkg: f.Pkg().Path(), typ: n.Obj().Name(), name: f.Name()}, true
}

// fieldMember returns the member naming field f of the struct type t
// (or of the struct t points to).
func fieldMember(t types.Type, f *types.Var) (member, bool) {
	n := namedOf(t)
	if n == nil || n.Obj().Pkg() == nil {
		return member{}, false
	}
	return member{pkg: n.Obj().Pkg().Path(), typ: n.Obj().Name(), name: f.Name()}, true
}

// typeMember returns the member naming the named type t (or the named type
// t points to).
func typeMember(t types.Type) (member, bool) {
	n := namedOf(t)
	if n == nil || n.Obj().Pkg() == nil {
		return member{}, false
	}
	return member{pkg: n.Obj().Pkg().Path(), name: n.Obj().Name()}, true
}

// namedOf returns the named type of t or of the type t points to, with
// type arguments removed.
func namedOf(t types.Type) *types.Named {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	n, _ := t.(*types.Named)
	if n == nil {
		return nil
	}
	return n.Origin()
}
