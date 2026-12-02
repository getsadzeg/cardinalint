package cardinalint

import (
	"cmp"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/ctrlflow"
	"golang.org/x/tools/go/ssa"
)

// newFlowAnalyzer returns the engine, with the wrapper sinks of sinks. It tracks values through the SSA form of each
// package. Every value is described by a set of atoms: client-controlled
// sources, and nodes of a package flow graph (parameters, free variables,
// struct fields, globals, captured locals). Each function is analyzed once
// its callees are, so a call applies the callee's result summary to its
// own arguments. Parameters, fields and captured variables are then
// resolved over the whole package, and every sink call whose label values
// may hold a source becomes a finding. Functions and methods other
// packages can call are summarized in facts, so the engine runs on every
// dependency; Analyzer reports the findings of the packages it is run on.
func newFlowAnalyzer(sinks *sinkConfig) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:       "cardinalintflow",
		Doc:        "tracks client-controlled request data to metric labels (engine of cardinalint)",
		Requires:   []*analysis.Analyzer{ctrlflow.Analyzer},
		Run:        func(pass *analysis.Pass) (any, error) { return runFlow(pass, sinks) },
		FactTypes:  []analysis.Fact{new(funcFact)},
		ResultType: reflect.TypeFor[*flowResult](),
	}
}

// flowResult is the result of the engine: the production code's package
// (nil for an external test package) and its findings.
type flowResult struct {
	pkg      *types.Package
	findings []finding
}

// A finding is a sink call whose label values may hold client-controlled
// data, or a problem of a -sinks entry, which once reports at most once.
type finding struct {
	pos     token.Pos
	message string
	once    bool
}

// state is the state of one run over one package.
type state struct {
	pass  *analysis.Pass
	code  *production
	reg   *registry
	ix    *index
	atoms *atoms
	text  *exprText

	summaries map[*ssa.Function][]set
	// stores maps each function to what it stores through each of its
	// parameters (see frame.stores).
	stores map[*ssa.Function][]set
	// graph maps each node atom to the atoms that flow into it.
	graph     map[atomID]set
	sinks     map[ssa.CallInstruction]*sinkSite
	sinkOrder []*sinkSite
	entries   map[*ssa.Function][]*entry // of wrappers
	entryAt   map[entryKey]*entry

	guards     map[*ssa.Function]*funcGuards
	allowlists map[*types.Var]bool
	reqMemo    map[reqKey]reqOrigin
	facts      map[*types.Func]*funcFact
	methodSigs map[member]*types.Signature
	pkgs       map[string]*types.Package
}

func runFlow(pass *analysis.Pass, sinks *sinkConfig) (any, error) {
	if len(productionFiles(pass)) == 0 {
		return &flowResult{}, nil // an external test package
	}
	code, err := productionOf(pass)
	if err != nil {
		return nil, err
	}
	a := &state{
		pass:       pass,
		code:       code,
		ix:         newIndex(code.ssa(pass)),
		atoms:      newAtoms(),
		text:       &exprText{files: code.files},
		summaries:  map[*ssa.Function][]set{},
		stores:     map[*ssa.Function][]set{},
		graph:      map[atomID]set{},
		sinks:      map[ssa.CallInstruction]*sinkSite{},
		entries:    map[*ssa.Function][]*entry{},
		entryAt:    map[entryKey]*entry{},
		guards:     map[*ssa.Function]*funcGuards{},
		allowlists: map[*types.Var]bool{},
		reqMemo:    map[reqKey]reqOrigin{},
		facts:      map[*types.Func]*funcFact{},
		methodSigs: map[member]*types.Signature{},
	}
	a.reg = newRegistry(append(slices.Clip(models), sinks.model(a.imported)))
	for _, scc := range a.ix.sccs() {
		a.analyzeSCC(scc)
	}
	concrete := a.solve()
	a.exportFacts(concrete)
	return &flowResult{code.pkg, a.findings(concrete)}, nil
}

// analyzeSCC analyzes mutually recursive functions until their summaries
// stop growing.
func (a *state) analyzeSCC(scc []*ssa.Function) {
	frames := make([]*frame, len(scc))
	for i, fn := range scc {
		frames[i] = &frame{
			fn:      fn,
			vals:    map[ssa.Value]set{},
			tuples:  map[ssa.Value][]set{},
			content: map[ssa.Value]set{},
			stores:  make([]set, len(fn.Params)),
		}
	}
	for {
		grew := false
		for _, fr := range frames {
			a.analyzeFunc(fr)
			old := a.summaries[fr.fn]
			sum := a.summarize(fr)
			for i := range sum {
				if i >= len(old) || len(sum[i]) > len(old[i]) {
					grew = true
				}
			}
			a.summaries[fr.fn] = sum
			for i, s := range fr.stores {
				var o set
				if old := a.stores[fr.fn]; i < len(old) {
					o = old[i]
				}
				if len(s) > len(o) {
					grew = true
				}
			}
			a.stores[fr.fn] = slices.Clone(fr.stores)
		}
		if !grew || !a.recursive(scc) {
			return
		}
	}
}

// recursive reports whether an SCC has a cycle (more than one function,
// or a function calling itself).
func (a *state) recursive(scc []*ssa.Function) bool {
	if len(scc) > 1 {
		return true
	}
	fn := scc[0]
	for _, site := range a.ix.callers[fn] {
		if site.caller == fn {
			return true
		}
	}
	return false
}

// solve resolves every node of the flow graph to the sources that may
// reach it.
func (a *state) solve() map[atomID]set {
	concrete := map[atomID]set{}
	users := map[atomID][]atomID{}
	var work []atomID
	for n, in := range a.graph {
		for _, id := range in {
			at := a.atoms.get(id)
			if at.isNode() {
				users[id] = append(users[id], n)
			}
		}
		if s := a.direct(in); len(s) > 0 {
			concrete[n] = s
			work = append(work, n)
		}
	}
	for len(work) > 0 {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		for _, u := range users[n] {
			if s := union(concrete[u], concrete[n]); len(s) > len(concrete[u]) {
				concrete[u] = s
				work = append(work, u)
			}
		}
	}
	return concrete
}

// direct returns the source atoms of s itself, without resolving nodes. A
// conditional source counts when its request parameter may be incoming.
func (a *state) direct(s set) set {
	var out set
	for _, id := range s {
		switch at := a.atoms.get(id); {
		case at.kind == atomSource:
			out = union(out, set{id})
		case at.kind == atomCondSource && a.paramIncoming(at.fn, at.idx):
			out = union(out, a.atoms.one(atom{kind: atomSource, src: at.src}))
		}
	}
	return out
}

// sources returns every source that may reach a value described by s.
func (a *state) sources(s set, concrete map[atomID]set) []*source {
	all := a.direct(s)
	for _, id := range s {
		if a.atoms.get(id).isNode() {
			all = union(all, concrete[id])
		}
	}
	var out []*source
	for _, id := range all {
		out = append(out, a.atoms.get(id).src)
	}
	return out
}

func (a *state) findings(concrete map[atomID]set) []finding {
	var out []finding
	labels := map[sinkPlace]set{}
	var places []sinkPlace
	for _, s := range a.sinkOrder {
		places = append(places, a.places(s.instr, s.helper, s.labels, labels)...)
	}
	for _, p := range places {
		srcs := a.sources(labels[p], concrete)
		if len(srcs) == 0 {
			continue
		}
		msg := "unbounded metric label: value comes from " + a.describe(srcs)
		if p.helper != "" {
			msg += ", passed to a label in " + p.helper
		}
		out = appendNew(out, finding{pos: position(p.instr), message: msg})
	}
	return out
}

// describe names every distinct source, in source order. Sources that read
// the same expression in several places are named once. Files are ordered
// by name: their token.Pos order depends on the order they were parsed in.
func (a *state) describe(srcs []*source) string {
	type named struct {
		posn token.Position
		text string
	}
	var all []named
	for _, s := range srcs {
		all = append(all, named{a.pass.Fset.Position(s.pos), s.String()})
	}
	slices.SortFunc(all, func(a, b named) int {
		return cmp.Or(
			cmp.Compare(a.posn.Filename, b.posn.Filename),
			cmp.Compare(a.posn.Offset, b.posn.Offset),
			cmp.Compare(a.text, b.text),
		)
	})
	var texts []string
	for _, n := range all {
		texts = appendNew(texts, n.text)
	}
	return strings.Join(texts, ", ")
}

// exportFacts summarizes the package's exported functions and methods for
// the packages that import it.
func (a *state) exportFacts(concrete map[atomID]set) {
	sinkParams := a.sinkParams()
	for _, fn := range a.ix.funcs {
		obj, ok := fn.Object().(*types.Func)
		if !ok || fn.Synthetic != "" || fn.Origin() != nil || !obj.Exported() || obj.Pkg() != a.code.pkg {
			continue
		}
		fact := &funcFact{SinkParams: sinkParams[fn]}
		for i, s := range a.summaries[fn] {
			r := a.resultFact(fn, s, concrete)
			a.requestResultFact(fn, i, &r)
			fact.Results = append(fact.Results, r)
		}
		for i, s := range a.stores[fn] {
			if r := a.resultFact(fn, s, concrete); len(r.Sources) > 0 || len(r.Params) > 0 {
				fact.Stores = append(fact.Stores, storeFact{Param: i, Value: r})
			}
		}
		if !fact.empty() {
			a.pass.ExportObjectFact(a.code.declared[obj], fact)
		}
	}
}

func (a *state) resultFact(fn *ssa.Function, s set, concrete map[atomID]set) resultFact {
	var r resultFact
	add := func(src *source, param int) {
		fs := factSource{Desc: src.desc, Expr: src.expr, Param: param}
		if !slices.Contains(r.Sources, fs) {
			r.Sources = append(r.Sources, fs)
		}
	}
	for _, id := range s {
		at := a.atoms.get(id)
		switch {
		case at.kind == atomSource:
			add(at.src, -1)
		case at.kind == atomCondSource && at.fn == fn:
			add(at.src, at.idx)
		case at.kind == atomParam && at.fn == fn:
			r.Params = append(r.Params, at.idx)
		case at.isNode():
			for _, c := range concrete[id] {
				add(a.atoms.get(c).src, -1)
			}
		}
	}
	return r
}

// requestResultFact records where result i of fn comes from when it is a
// request object.
func (a *state) requestResultFact(fn *ssa.Function, i int, r *resultFact) {
	if !a.requestObjectType(fn.Signature.Results().At(i).Type()) {
		return
	}
	var o reqOrigin
	for _, ret := range a.ix.returns[fn] {
		o.add(a.requestOrigin(ret.Results[i], fn))
	}
	r.ReqIn, r.ReqOut = o.in, o.out
	for _, p := range o.params {
		if p.Parent() == fn {
			r.ReqParams = append(r.ReqParams, paramIndex(p))
		} else if a.isRequestType(p.Type()) {
			r.ReqIn = true
		}
	}
}

// sinkParams returns, for each function, the parameters whose values
// reach a sink call's labels.
func (a *state) sinkParams() map[*ssa.Function][]int {
	reached := map[atomID]bool{}
	var work []atomID
	visit := func(s set) {
		for _, id := range s {
			if a.atoms.get(id).isNode() && !reached[id] {
				reached[id] = true
				work = append(work, id)
			}
		}
	}
	for _, s := range a.sinkOrder {
		visit(s.labels)
	}
	for len(work) > 0 {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		visit(a.graph[n])
	}
	out := map[*ssa.Function][]int{}
	for id := range reached {
		if at := a.atoms.get(id); at.kind == atomParam {
			out[at.fn] = append(out[at.fn], at.idx)
		}
	}
	for _, ps := range out {
		slices.Sort(ps)
	}
	return out
}
