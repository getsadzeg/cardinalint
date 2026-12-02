package cardinalint

import (
	"fmt"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

// sinkConfig is the value of -sinks: wrapper functions and methods whose
// arguments from a declared parameter on are metric label values.
//
// Each entry is <importpath>.<Func>:<argIndex> or
// <importpath>.<Type>.<Method>:<argIndex>, where argIndex counts the
// declared parameters from 0 (a method's receiver is not counted). The
// last element of an import path may contain dots, so "a.b.c" names
// either function c of package a.b or method c of type b in package a;
// both are declared, and only the one that exists matches calls.
type sinkConfig struct {
	text    string
	entries []sinkEntry
}

type sinkEntry struct {
	name string // <importpath>.<Func> or <importpath>.<Type>.<Method>
	arg  int
}

const sinksFormat = "<importpath>.<Func>:<argIndex> or <importpath>.<Type>.<Method>:<argIndex>"

// parseSinks parses entries separated by commas (or newlines); blanks
// around entries and empty entries are ignored.
func parseSinks(s string) ([]sinkEntry, error) {
	var out []sinkEntry
	seen := map[string]int{}
	for _, text := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '\n' }) {
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		e, err := parseSinkEntry(text)
		if err != nil {
			return nil, err
		}
		if arg, ok := seen[e.name]; ok && arg != e.arg {
			return nil, fmt.Errorf("sinks entry %q: %s is already declared with argument index %d", text, e.name, arg)
		}
		seen[e.name] = e.arg
		out = append(out, e)
	}
	return out, nil
}

func parseSinkEntry(text string) (sinkEntry, error) {
	colon := strings.LastIndexByte(text, ':')
	if colon < 0 {
		return sinkEntry{}, fmt.Errorf("sinks entry %q: missing :<argIndex>; want %s", text, sinksFormat)
	}
	name, idx := text[:colon], text[colon+1:]
	arg, err := strconv.Atoi(idx)
	if err != nil || arg < 0 || strings.HasPrefix(idx, "+") {
		return sinkEntry{}, fmt.Errorf("sinks entry %q: argument index %q is not a non-negative integer", text, idx)
	}
	e := sinkEntry{name: name, arg: arg}
	if len(e.rules()) == 0 || strings.ContainsFunc(name, invalidPathRune) {
		return sinkEntry{}, fmt.Errorf("sinks entry %q: %q is not a qualified function or method name; want %s", text, name, sinksFormat)
	}
	return e, nil
}

// invalidPathRune reports whether r cannot appear in an import path or
// identifier ("pkg.(*T).M" is not accepted: write pkg.T.M).
func invalidPathRune(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("-._~/+", r)
}

// rules returns the sink rules an entry may mean: a package-level function,
// and a method when the name has a type element.
func (e sinkEntry) rules() []sinkRule {
	slash := strings.LastIndexByte(e.name, '/')
	parts := strings.Split(e.name[slash+1:], ".")
	n := len(parts)
	if n < 2 || !token.IsIdentifier(parts[n-1]) {
		return nil
	}
	pkg := func(i int) string {
		return e.name[:slash+1] + strings.Join(parts[:i], ".")
	}
	if pkg(n-1) == "" || strings.HasSuffix(pkg(n-1), "/") {
		return nil
	}
	rules := []sinkRule{{m: fn(pkg(n-1), parts[n-1]), from: e.arg}}
	if n >= 3 && token.IsIdentifier(parts[n-2]) && pkg(n-2) != "" && !strings.HasSuffix(pkg(n-2), "/") {
		// The receiver is operand 0.
		rules = append(rules, sinkRule{m: method(pkg(n-2), parts[n-2], parts[n-1]), from: e.arg + 1})
	}
	return rules
}

// Set implements flag.Value.
func (c *sinkConfig) Set(s string) error {
	entries, err := parseSinks(s)
	if err != nil {
		return err
	}
	c.text, c.entries = s, entries
	return nil
}

// String implements flag.Value.
func (c *sinkConfig) String() string {
	if c == nil {
		return ""
	}
	return c.text
}

// model returns the sink rules of the configuration. A method named
// through a type that does not declare it (gmetric.Counter.Inc, promoted
// from the embedded gmetric.CounterPerformer) also declares the method
// where it is declared, which is what calls resolve to; imported looks up
// the packages visible from the analyzed package.
func (c *sinkConfig) model(imported func(path string) *types.Package) *model {
	m := &model{}
	if c == nil {
		return m
	}
	for _, e := range c.entries {
		for _, r := range e.rules() {
			m.sinks = append(m.sinks, r)
			if r.m.typ == "" {
				continue
			}
			if d, ok := declaringMember(imported, r.m); ok && d != r.m {
				m.sinks = append(m.sinks, sinkRule{m: d, from: r.from})
			}
		}
	}
	return m
}

// declaringMember returns the member that declares method m, through
// embedded fields and interfaces, when m's package is visible.
func declaringMember(imported func(path string) *types.Package, m member) (member, bool) {
	p := imported(m.pkg)
	if p == nil {
		return member{}, false
	}
	tn, _ := p.Scope().Lookup(m.typ).(*types.TypeName)
	if tn == nil {
		return member{}, false
	}
	obj, _, _ := types.LookupFieldOrMethod(tn.Type(), true, p, m.name)
	f, _ := obj.(*types.Func)
	return funcMember(f)
}

// sinkProblems returns the entries that name nothing in pkg, the analyzed
// production code, or in a direct import of it, at the package clause or
// at the import.
func sinkProblems(pass *analysis.Pass, pkg *types.Package, sinks *sinkConfig) []finding {
	if len(sinks.entries) == 0 || pkg == nil {
		return nil
	}
	var out []finding
	check := func(p *types.Package, pos token.Pos) {
		for _, e := range sinks.entries {
			if msg := e.problem(p, pkg); msg != "" {
				out = append(out, finding{pos: pos, message: msg, once: true})
			}
		}
	}
	files := productionFiles(pass)
	if len(pass.IgnoredFiles) == 0 {
		check(pkg, files[0].Package)
	}
	for _, f := range files {
		for _, spec := range f.Imports {
			if name := pass.TypesInfo.PkgNameOf(spec); name != nil {
				check(name.Imported(), spec.Pos())
			}
		}
	}
	return out
}

// problem says why the entry names nothing in p, the analyzed package or a
// direct import of it. It returns "" when that is uncertain: the entry may
// mean another package, the name is unexported in an import, a type is
// missing from an import or is unexported, or a function declares it. A
// missing exported type of the analyzed package is reported, since a
// package path element is not written in upper case.
func (e sinkEntry) problem(p, analyzed *types.Package) string {
	rules := e.rules()
	m := rules[len(rules)-1].m
	if m.pkg != p.Path() || p != analyzed && !(token.IsExported(m.name) && (m.typ == "" || token.IsExported(m.typ))) {
		return ""
	}
	obj := p.Scope().Lookup(m.name)
	if m.typ != "" {
		tn, _ := p.Scope().Lookup(m.typ).(*types.TypeName)
		dotted := func(q *types.Package) bool { return q.Path() == rules[0].m.pkg }
		if dotted(analyzed) || slices.ContainsFunc(analyzed.Imports(), dotted) {
			return ""
		}
		obj = nil
		if tn != nil {
			obj, _, _ = types.LookupFieldOrMethod(tn.Type(), true, p, m.name)
		} else if p != analyzed || !token.IsExported(m.typ) || localType(p, p.Scope(), m.typ) {
			return ""
		}
	}
	f, _ := obj.(*types.Func)
	if f != nil && e.arg < f.Signature().Params().Len() {
		return ""
	}
	problem := "no such function or method"
	if f != nil {
		problem = fmt.Sprintf("no parameter %d, counted from 0", e.arg)
	}
	return fmt.Sprintf("sinks entry \"%s:%d\": %s", e.name, e.arg, problem)
}

// localType reports whether a function of p in scope s declares a type
// named name (not a type parameter, nor a dot import into a file scope).
func localType(p *types.Package, s *types.Scope, name string) bool {
	for i := range s.NumChildren() {
		c := s.Child(i)
		tn, _ := c.Lookup(name).(*types.TypeName)
		if tn != nil && tn.Pkg() == p && !isTypeParam(tn) || localType(p, c, name) {
			return true
		}
	}
	return false
}

func isTypeParam(tn *types.TypeName) bool {
	_, ok := tn.Type().(*types.TypeParam)
	return ok
}
