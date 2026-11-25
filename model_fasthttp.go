package cardinalint

const fasthttpPkg = "github.com/valyala/fasthttp"

// fasthttpModel describes valyala/fasthttp. A *fasthttp.RequestCtx is
// always server-side; a *fasthttp.Request is incoming unless every origin
// is a client one (AcquireRequest, a RoundTripper argument, or a request
// the program builds). The path, Host, URI, headers and client address of
// an incoming request are sources; ctx.UserValue holds whatever the program
// or router stored and is not.
var fasthttpModel = model{
	incomingTypes: []member{typeName(fasthttpPkg, "RequestCtx")},
	requestTypes:  []member{typeName(fasthttpPkg, "Request")},
	outgoingCallbacks: []member{
		method(fasthttpPkg, "RoundTripper", "RoundTrip"),
	},
	requests: []requestRule{
		{m: field(fasthttpPkg, "RequestCtx", "Request"), base: 0},
		{m: method(fasthttpPkg, "RequestCtx", "URI"), base: 0},
		{m: field(fasthttpPkg, "Request", "Header"), base: 0},
		{m: method(fasthttpPkg, "Request", "URI"), base: 0},
		{m: fn(fasthttpPkg, "AcquireRequest"), base: noBase, outgoing: true},
	},
	sources: []sourceRule{
		{m: method(fasthttpPkg, "RequestCtx", "Path"), desc: "request URL path", base: 0},
		{m: method(fasthttpPkg, "RequestCtx", "Host"), desc: "request Host", base: 0},
		{m: method(fasthttpPkg, "RequestCtx", "RequestURI"), desc: "request URI", base: 0},
		{m: method(fasthttpPkg, "RequestCtx", "Referer"), desc: "request header", base: 0},
		{m: method(fasthttpPkg, "RequestCtx", "UserAgent"), desc: "request header", base: 0},
		{m: method(fasthttpPkg, "RequestCtx", "RemoteAddr"), desc: "client address", base: 0},
		{m: method(fasthttpPkg, "RequestCtx", "RemoteIP"), desc: "client address", base: 0},

		{m: method(fasthttpPkg, "Request", "Host"), desc: "request Host", base: 0},
		{m: method(fasthttpPkg, "Request", "RequestURI"), desc: "request URI", base: 0},

		{m: method(fasthttpPkg, "URI", "Path"), desc: "request URL path", base: 0},
		{m: method(fasthttpPkg, "URI", "PathOriginal"), desc: "request URL path", base: 0},
		{m: method(fasthttpPkg, "URI", "LastPathSegment"), desc: "request URL path", base: 0},
		{m: method(fasthttpPkg, "URI", "Host"), desc: "request Host", base: 0},
		{m: method(fasthttpPkg, "URI", "RequestURI"), desc: "request URI", base: 0},
		{m: method(fasthttpPkg, "URI", "FullURI"), desc: "request URL", base: 0},
		{m: method(fasthttpPkg, "URI", "String"), desc: "request URL", base: 0},

		{m: method(fasthttpPkg, "RequestHeader", "Peek"), desc: "request header", base: 0},
		{m: method(fasthttpPkg, "RequestHeader", "PeekBytes"), desc: "request header", base: 0},
		{m: method(fasthttpPkg, "RequestHeader", "PeekAll"), desc: "request header", base: 0},
		{m: method(fasthttpPkg, "RequestHeader", "UserAgent"), desc: "request header", base: 0},
		{m: method(fasthttpPkg, "RequestHeader", "Referer"), desc: "request header", base: 0},
		{m: method(fasthttpPkg, "RequestHeader", "ContentType"), desc: "request header", base: 0},
		{m: method(fasthttpPkg, "RequestHeader", "Host"), desc: "request Host", base: 0},
		{m: method(fasthttpPkg, "RequestHeader", "RequestURI"), desc: "request URI", base: 0},
	},
	bounded: []member{
		method(fasthttpPkg, "RequestCtx", "Method"),
		method(fasthttpPkg, "RequestHeader", "Method"),
	},
	transforms: []transformRule{
		// ctx.RemoteAddr().String(): net.Addr is an interface.
		{m: method("net", "Addr", "String"), dest: -1},
	},
}
