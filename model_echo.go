package cardinalint

const (
	echoV4 = "github.com/labstack/echo/v4"
	echoV5 = "github.com/labstack/echo/v5"
)

// echoV4Model describes echo v4, whose Context is an interface: c.Request()
// is the server request, c.Param and c.ParamValues come from the path,
// c.RealIP is the client address; c.Path() is the route template.
var echoV4Model = model{
	incomingTypes: []member{typeName(echoV4, "Context")},
	requests: []requestRule{
		{m: method(echoV4, "Context", "Request"), base: 0},
	},
	sources: []sourceRule{
		{m: method(echoV4, "Context", "Param"), desc: "path parameter", base: 0},
		{m: method(echoV4, "Context", "ParamValues"), desc: "path parameter", base: 0},
		{m: method(echoV4, "Context", "RealIP"), desc: "client address", base: 0},
	},
	bounded: []member{
		method(echoV4, "Context", "Path"),
		method(echoV4, "Context", "ParamNames"),
		method(echoV4, "Context", "Scheme"),
	},
}

// echoV5Model describes echo v5, whose Context is a struct. Path
// parameters are PathValues (Name from the route, Value from the path).
var echoV5Model = model{
	incomingTypes: []member{typeName(echoV5, "Context")},
	requests: []requestRule{
		{m: method(echoV5, "Context", "Request"), base: 0},
		{m: method(echoV5, "Context", "PathValues"), base: 0},
	},
	sources: []sourceRule{
		{m: method(echoV5, "Context", "Param"), desc: "path parameter", base: 0},
		{m: method(echoV5, "Context", "ParamOr"), desc: "path parameter", base: 0},
		{m: fn(echoV5, "PathParam"), desc: "path parameter", base: 0},
		{m: fn(echoV5, "PathParamOr"), desc: "path parameter", base: 0},
		{m: method(echoV5, "PathValues", "Get"), desc: "path parameter", base: 0},
		{m: method(echoV5, "PathValues", "GetOr"), desc: "path parameter", base: 0},
		{m: field(echoV5, "PathValue", "Value"), desc: "path parameter", base: 0},
		{m: method(echoV5, "Context", "RealIP"), desc: "client address", base: 0},
	},
	bounded: []member{
		method(echoV5, "Context", "Path"),
		method(echoV5, "Context", "RouteInfo"),
		method(echoV5, "Context", "Scheme"),
		field(echoV5, "PathValue", "Name"),
	},
}
