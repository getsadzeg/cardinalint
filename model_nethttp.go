package cardinalint

const (
	nethttp = "net/http"
	neturl  = "net/url"
)

// netHTTPModel describes net/http server requests. A *http.Request is
// incoming unless every origin is outgoing: built by NewRequest, the
// Request of a client Response, or the argument of a RoundTripper.
var netHTTPModel = model{
	requestTypes: []member{typeName(nethttp, "Request")},
	outgoingCallbacks: []member{
		method(nethttp, "RoundTripper", "RoundTrip"),
	},
	containerSources: []sourceRule{
		{m: typeName(nethttp, "Header"), desc: "request header"},
	},
	requests: []requestRule{
		{m: field(nethttp, "Request", "URL"), base: 0},
		{m: field(nethttp, "Request", "Header"), base: 0},
		{m: method(nethttp, "Request", "WithContext"), base: 0},
		{m: method(nethttp, "Request", "Clone"), base: 0},
		{m: field(nethttp, "Response", "Request"), base: noBase, outgoing: true},
		{m: fn(nethttp, "NewRequest"), base: noBase, outgoing: true},
		{m: fn(nethttp, "NewRequestWithContext"), base: noBase, outgoing: true},
	},
	sources: []sourceRule{
		{m: field(neturl, "URL", "Path"), desc: "request URL path", base: 0},
		{m: field(neturl, "URL", "RawPath"), desc: "request URL path", base: 0},
		{m: field(neturl, "URL", "Host"), desc: "request URL host", base: 0},
		{m: method(neturl, "URL", "String"), desc: "request URL", base: 0},
		{m: method(neturl, "URL", "EscapedPath"), desc: "request URL path", base: 0},
		{m: method(neturl, "URL", "RequestURI"), desc: "request URI", base: 0},
		{m: method(neturl, "URL", "Hostname"), desc: "request URL host", base: 0},
		{m: field(nethttp, "Request", "Host"), desc: "request Host", base: 0},
		{m: field(nethttp, "Request", "RequestURI"), desc: "request URI", base: 0},
		{m: field(nethttp, "Request", "RemoteAddr"), desc: "client address", base: 0},
		{m: method(nethttp, "Request", "UserAgent"), desc: "request header", base: 0},
		{m: method(nethttp, "Request", "Referer"), desc: "request header", base: 0},
		{m: method(nethttp, "Request", "PathValue"), desc: "path parameter", base: 0},
		{m: method(nethttp, "Header", "Get"), desc: "request header", base: 0},
		{m: method(nethttp, "Header", "Values"), desc: "request header", base: 0},
	},
	bounded: []member{
		field(nethttp, "Request", "Pattern"),
		field(nethttp, "Request", "Method"),
	},
}
