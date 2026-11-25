package cardinalint

const chiV5 = "github.com/go-chi/chi/v5"

// chiModel describes chi v5. A *chi.Context is the routing context of an
// incoming request: its URL parameter values and the remaining RoutePath
// come from the requested path; RoutePattern and RoutePatterns are route
// templates.
var chiModel = model{
	incomingTypes: []member{typeName(chiV5, "Context")},
	requests: []requestRule{
		{m: field(chiV5, "Context", "URLParams"), base: 0},
	},
	sources: []sourceRule{
		{m: fn(chiV5, "URLParam"), desc: "path parameter", base: 0},
		// The context holds chi's routing context only for an incoming
		// request.
		{m: fn(chiV5, "URLParamFromCtx"), desc: "path parameter", base: noBase},
		{m: method(chiV5, "Context", "URLParam"), desc: "path parameter", base: 0},
		{m: field(chiV5, "RouteParams", "Values"), desc: "path parameter", base: 0},
		{m: field(chiV5, "Context", "RoutePath"), desc: "request URL path", base: 0},
	},
	bounded: []member{
		fn(chiV5, "RouteContext"),
		method(chiV5, "Context", "RoutePattern"),
		field(chiV5, "Context", "RoutePatterns"),
		field(chiV5, "Context", "RouteMethod"),
		field(chiV5, "RouteParams", "Keys"),
	},
}
