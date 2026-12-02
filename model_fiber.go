package cardinalint

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

const (
	fiberV2 = "github.com/gofiber/fiber/v2"
	fiberV3 = "github.com/gofiber/fiber/v3"
)

// fiberV2Model describes gofiber/fiber v2 (*fiber.Ctx, a struct) and
// fiberV3Model fiber v3 (fiber.Ctx, an interface). The raw path, URL,
// Host, headers, path parameters and client IPs are sources.
//
// c.Route().Path is the registered route everywhere except in a function
// registered as the app's ErrorHandler (fiber.Config{ErrorHandler: ...}):
// for a request that matched no route it is the raw path there (or the
// mount path of the last middleware that ran). The comments in
// testdata/src/fiber/errorhandler.go explain the status codes and guards,
// and testdata/witness/fiberroute shows this at runtime.
var fiberV2Model = fiberModel(fiberV2, "Ctx")

var fiberV3Model = fiberModel(fiberV3, "Ctx")

// fiberUtilsModel describes fiber's copy and zero-copy conversion helpers
// (github.com/gofiber/fiber/v2/utils, and github.com/gofiber/utils, v1 and
// v2, which fiber v3 uses): each result holds its argument. Fiber's docs
// tell handlers to copy request values with utils.CopyString before
// keeping them, so the raw path often goes through one.
var fiberUtilsModel = model{
	transforms: fiberCopyHelpers(fiberV2+"/utils", "github.com/gofiber/utils", "github.com/gofiber/utils/v2"),
}

func fiberCopyHelpers(pkgs ...string) []transformRule {
	var out []transformRule
	for _, pkg := range pkgs {
		for _, name := range []string{
			"CopyString", "CopyBytes",
			"UnsafeString", "UnsafeBytes",
			"ImmutableString", "GetString", "GetBytes", // deprecated aliases
		} {
			out = append(out, transformRule{m: fn(pkg, name), dest: -1})
		}
	}
	return out
}

func fiberModel(pkg, ctx string) model {
	src := func(name, desc string) sourceRule {
		return sourceRule{m: method(pkg, ctx, name), desc: desc, base: 0}
	}
	return model{
		incomingTypes: []member{typeName(pkg, ctx)},
		requests: []requestRule{
			{m: method(pkg, ctx, "Route"), base: 0},
			{m: method(pkg, ctx, "Request"), base: 0},
			{m: method(pkg, ctx, "Context"), base: 0},    // v2: *fasthttp.RequestCtx
			{m: method(pkg, ctx, "RequestCtx"), base: 0}, // v3
			{m: method(pkg, ctx, "URI"), base: 0},        // v3: *fasthttp.URI
		},
		sources: []sourceRule{
			src("Path", "request URL path"),
			src("OriginalURL", "request URL"),
			src("BaseURL", "request Host"),
			src("FullURL", "request URL"),
			src("Hostname", "request Host"),
			src("Host", "request Host"),
			src("Subdomains", "request Host"),
			src("Get", "request header"),
			src("GetReqHeaders", "request header"),
			src("GetHeaders", "request header"),
			src("UserAgent", "request header"),
			src("Referer", "request header"),
			src("Origin", "request header"),
			src("Params", "path parameter"),
			src("AllParams", "path parameter"),
			src("IP", "client address"),
			src("IPs", "client address"),
			{
				m:    field(pkg, "Route", "Path"),
				desc: "route path in the ErrorHandler (raw path for unmatched requests)",
				base: 0,
				when: storedInField(pkg, "Config", "ErrorHandler"),
				// No route: the router found none (404, 405), or the
				// server rejected the request before routing it.
				unless: &statusGuard{errType: typeName(pkg, "Error"), field: "Code",
					codes: []int64{400, 404, 405, 408, 413, 431, 501, 502}},
			},
		},
		bounded: []member{
			method(pkg, ctx, "Method"),
			method(pkg, ctx, "Protocol"),
			method(pkg, ctx, "Scheme"),
			method(pkg, ctx, "FullPath"),
			method(pkg, ctx, "RouteName"),
			method(pkg, ctx, "MountPath"),
			method(pkg, ctx, "GetRespHeader"),
			field(pkg, "Route", "Name"),
			field(pkg, "Route", "Method"),
			field(pkg, "Route", "Params"),
		},
		routeTables: []member{
			method(pkg, "App", "GetRoutes"),
			method(pkg, "App", "Stack"),
		},
	}
}

// storedInField returns a sourceRule condition that holds in the funcs the
// package stores in field name of struct type typ of package pkg (and in
// the closures they declare).
func storedInField(pkg, typ, name string) func(*index, *ssa.Function) bool {
	return func(ix *index, fn *ssa.Function) bool {
		for f, vals := range ix.fieldStores {
			if !isStructField(f, pkg, typ, name) {
				continue
			}
			for _, g := range ix.funcsStored(vals, map[ssa.Value]bool{}) {
				for h := fn; h != nil; h = h.Parent() {
					// A method value (ErrorHandler: h.handle) is stored
					// as its bound wrapper, which names the method.
					if g == h || (g.Object() != nil && g.Object() == h.Object()) {
						return true
					}
				}
			}
		}
		return false
	}
}

func isStructField(f *types.Var, pkg, typ, name string) bool {
	if !f.IsField() || f.Name() != name || f.Pkg() == nil || f.Pkg().Path() != pkg {
		return false
	}
	tn, ok := f.Pkg().Scope().Lookup(typ).(*types.TypeName)
	if !ok {
		return false
	}
	s, ok := tn.Type().Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for i := 0; i < s.NumFields(); i++ {
		if s.Field(i) == f {
			return true
		}
	}
	return false
}
