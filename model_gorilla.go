package cardinalint

const gorillaMux = "github.com/gorilla/mux"

// gorillaModel describes gorilla/mux: mux.Vars(r) holds the path parameter
// values of the request; the matched route's template, regexp and name are
// bounded.
var gorillaModel = model{
	sources: []sourceRule{
		{m: fn(gorillaMux, "Vars"), desc: "path parameter", base: 0},
	},
	bounded: []member{
		fn(gorillaMux, "CurrentRoute"),
		method(gorillaMux, "Route", "GetPathTemplate"),
		method(gorillaMux, "Route", "GetPathRegexp"),
		method(gorillaMux, "Route", "GetHostTemplate"),
		method(gorillaMux, "Route", "GetName"),
		method(gorillaMux, "Route", "GetMethods"),
	},
}
