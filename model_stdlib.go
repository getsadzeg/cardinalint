package cardinalint

// stdlibModel lists the standard library string transforms: their results
// keep client-controlled data (concatenation and conversions are handled
// by the engine). Results that are not strings, byte slices or containers
// (a bool from strings.HasPrefix, an int from len) never carry it.
var stdlibModel = model{
	transformPkgs: []string{
		"strings", "bytes", "fmt", "strconv", "path", "path/filepath",
		"html", "slices", "maps", "unicode/utf8",
	},
	transforms: []transformRule{
		{m: method("strings", "Builder", "Write"), dest: 0},
		{m: method("strings", "Builder", "WriteString"), dest: 0},
		{m: method("strings", "Builder", "WriteByte"), dest: 0},
		{m: method("strings", "Builder", "WriteRune"), dest: 0},
		{m: method("bytes", "Buffer", "Write"), dest: 0},
		{m: method("bytes", "Buffer", "WriteString"), dest: 0},
		{m: method("bytes", "Buffer", "WriteByte"), dest: 0},
		{m: method("bytes", "Buffer", "WriteRune"), dest: 0},
		{m: fn("fmt", "Fprint"), dest: 0},
		{m: fn("fmt", "Fprintf"), dest: 0},
		{m: fn("fmt", "Fprintln"), dest: 0},

		{m: fn("net/url", "PathUnescape"), dest: -1},
		{m: fn("net/url", "PathEscape"), dest: -1},
		{m: fn("net/url", "QueryUnescape"), dest: -1},
		{m: fn("net/url", "QueryEscape"), dest: -1},
		{m: fn("net/url", "JoinPath"), dest: -1},

		{m: fn("net", "SplitHostPort"), dest: -1},
		{m: fn("net", "JoinHostPort"), dest: -1},
		{m: fn("net", "ParseIP"), dest: -1},
		{m: method("net", "IP", "String"), dest: -1},
		{m: method("net", "IP", "To4"), dest: -1},
		{m: method("net", "IP", "To16"), dest: -1},
		{m: fn("net/netip", "ParseAddr"), dest: -1},
		{m: fn("net/netip", "MustParseAddr"), dest: -1},
		{m: fn("net/netip", "ParseAddrPort"), dest: -1},
		{m: method("net/netip", "Addr", "String"), dest: -1},
		{m: method("net/netip", "Addr", "Unmap"), dest: -1},
		{m: method("net/netip", "AddrPort", "Addr"), dest: -1},
		{m: method("net/netip", "AddrPort", "String"), dest: -1},
	},
}
