package cardinalint

const ginPkg = "github.com/gin-gonic/gin"

// ginModel describes gin. A *gin.Context always belongs to an incoming
// request: c.Request is the server request, c.Params its path parameters
// (Key is the name from the route, Value comes from the path). c.FullPath()
// is the route template; c.Get reads the context's own key/value store.
var ginModel = model{
	incomingTypes: []member{typeName(ginPkg, "Context")},
	requests: []requestRule{
		{m: field(ginPkg, "Context", "Request"), base: 0},
		{m: field(ginPkg, "Context", "Params"), base: 0},
	},
	sources: []sourceRule{
		{m: method(ginPkg, "Context", "Param"), desc: "path parameter", base: 0},
		{m: method(ginPkg, "Params", "ByName"), desc: "path parameter", base: 0},
		{m: method(ginPkg, "Params", "Get"), desc: "path parameter", base: 0},
		{m: field(ginPkg, "Param", "Value"), desc: "path parameter", base: 0},
		{m: method(ginPkg, "Context", "GetHeader"), desc: "request header", base: 0},
		{m: method(ginPkg, "Context", "ClientIP"), desc: "client address", base: 0},
		{m: method(ginPkg, "Context", "RemoteIP"), desc: "client address", base: 0},
	},
	bounded: []member{
		method(ginPkg, "Context", "FullPath"),
		method(ginPkg, "Context", "HandlerName"),
		field(ginPkg, "Param", "Key"),
	},
}
