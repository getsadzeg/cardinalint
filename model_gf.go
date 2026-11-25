package cardinalint

const (
	gfGhttp = "github.com/gogf/gf/v2/net/ghttp"
	gfGvar  = "github.com/gogf/gf/v2/container/gvar"
)

// gfModel describes gogf/gf v2 ghttp. A *ghttp.Request is always a server
// request; it embeds the *http.Request, so r.URL.Path and r.Host are
// covered by the net/http model. r.Router.Uri (also reached through
// GetServeHandler().Handler.Router) is the registered route. gvar.Var
// values carry whatever they wrap.
var gfModel = model{
	incomingTypes: []member{typeName(gfGhttp, "Request")},
	sources: []sourceRule{
		{m: method(gfGhttp, "Request", "GetHost"), desc: "request Host", base: 0},
		{m: method(gfGhttp, "Request", "GetUrl"), desc: "request URL", base: 0},
		{m: method(gfGhttp, "Request", "GetHeader"), desc: "request header", base: 0},
		{m: method(gfGhttp, "Request", "GetReferer"), desc: "request header", base: 0},
		{m: method(gfGhttp, "Request", "GetClientIp"), desc: "client address", base: 0},
		{m: method(gfGhttp, "Request", "GetRemoteIp"), desc: "client address", base: 0},
		{m: method(gfGhttp, "Request", "GetRouter"), desc: "path parameter", base: 0},
		{m: method(gfGhttp, "Request", "GetRouterMap"), desc: "path parameter", base: 0},
	},
	bounded: []member{
		field(gfGhttp, "Router", "Uri"),
		field(gfGhttp, "Router", "Method"),
		field(gfGhttp, "Router", "Domain"),
		method(gfGhttp, "Request", "GetServeHandler"),
		method(gfGhttp, "Request", "GetSchema"),
	},
	transformPkgs: []string{gfGvar},
}
