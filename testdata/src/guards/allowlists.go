package guards

import (
	"net/http"
	"strconv"
	"strings"
)

// Maps that are not allowlists: client data can be among their keys.

// Other packages can add keys to an exported map.
var KnownHosts = map[string]bool{"example.com": true}

func exportedMap(w http.ResponseWriter, r *http.Request) {
	if h := r.Host; KnownHosts[h] {
		requests.WithLabelValues(h).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

// Keys built up in a loop: the client decides how many there are.
var grown = map[string]struct{}{}

func grow(w http.ResponseWriter, r *http.Request) {
	key := "/"
	for range r.URL.Path {
		key += "a"
		grown[key] = struct{}{}
	}
	p := r.URL.Path
	if _, ok := grown[p]; ok {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// The same with a helper that calls itself.
var deep = map[string]bool{}

func addDeep(key string, n int) {
	if n > 0 {
		deep[key] = true
		addDeep(key+"a", n-1)
	}
}

func recursiveKeys(w http.ResponseWriter, r *http.Request) {
	addDeep("/", len(r.URL.Path))
	if p := r.URL.Path; deep[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// A map handed to another function, which may write to it.
var shared = map[string]bool{}

func register(m map[string]bool, key string) { m[key] = true }

func sharedMap(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	register(shared, p)
	if shared[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// A map that another variable also holds.
var aliased, alias map[string]bool

func init() {
	m := map[string]bool{"/": true}
	aliased, alias = m, m
}

func aliasedMap(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	alias[p] = true
	if aliased[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// A map replaced by one from elsewhere.
var replaced = map[string]bool{}

func replace(m map[string]bool) { replaced = m }

func replacedMap(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if replaced[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// A local map may hold anything.
func localMap(seen map[string]bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if seen[p] {
			requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
		}
		if _, ok := seen[p]; ok {
			requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
		}
	}
}

// Not in the list: the branch that keeps the value is the other one.
func notListed(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if _, ok := knownPaths[p]; !ok {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
	if !knownBoolPaths[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// A listed value bounds the parts it was made of, not a value made from it.
func partListed(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if !knownBoolPaths[p] {
		return
	}
	requests.WithLabelValues(p + r.Host).Inc() // want `value comes from request Host \(r\.Host\)$`
}

// Client data among the keys, on one of two paths.
var mixed = map[string]bool{}

func fillMixed(r *http.Request, fixed bool) {
	key := "/"
	if !fixed {
		key = r.Host
	}
	mixed[key] = true
	mixed["/"+r.Method] = true
}

func mixedMap(w http.ResponseWriter, r *http.Request) {
	if h := r.Host; mixed[h] {
		requests.WithLabelValues(h).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

// Allowlists in an unexported field, filled with constants only.
type router struct{ known map[string]bool }

func newRouter() *router {
	known := map[string]bool{"/a": true}
	known["/"+"d"] = true
	return &router{known: known}
}

func (rt *router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if !rt.known[p] {
		p = "other"
	}
	requests.WithLabelValues(p).Inc()
	delete(rt.known, "/a")
	requests.WithLabelValues(strconv.Itoa(len(rt.known))).Inc()
}

// The same field read through a value.
func (rt router) check(w http.ResponseWriter, r *http.Request) {
	if p := r.URL.Path; rt.known[p] {
		requests.WithLabelValues(p).Inc()
	}
}

// Keys held in interfaces.
var knownAny = map[any]bool{"/a": true}

func interfaceKeys(w http.ResponseWriter, r *http.Request) {
	if p := r.URL.Path; knownAny[p] {
		requests.WithLabelValues(p).Inc()
	}
}

// A map handed out by a function, and one held in an interface.
var handedOut = map[string]bool{"/": true}

func routes() map[string]bool { return handedOut }

func returnedMap(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	routes()[p] = true
	if handedOut[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

var boxed = map[string]bool{"/": true}

func boxedMap(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	var v any = boxed
	v.(map[string]bool)[p] = true
	if boxed[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request URL path \(r\.URL\.Path\)$`
	}
}

// Keys made from client data.

var prefixed = map[string]bool{}

func prefixedKeys(w http.ResponseWriter, r *http.Request) {
	p := "/" + r.Host
	prefixed[p] = true
	if prefixed[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

var cleaned = map[string]bool{}

func clean(s string) string { return strings.TrimSpace(s) }

func cleanedKeys(w http.ResponseWriter, r *http.Request) {
	p := r.Host
	cleaned[clean(p)] = true
	if cleaned[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

// The same helper with a constant.
var cleanedConstants = map[string]bool{}

func init() { cleanedConstants[clean(" /a ")] = true }

func cleanedConstantKeys(w http.ResponseWriter, r *http.Request) {
	if p := r.URL.Path; cleanedConstants[p] {
		requests.WithLabelValues(p).Inc()
	}
}

var lowered = map[string]bool{}

func loweredKeys(w http.ResponseWriter, r *http.Request) {
	p := r.Host
	lowered[strings.ToLower(p)] = true
	if lowered[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

var listed = map[string]bool{}

func listedKeys(w http.ResponseWriter, r *http.Request) {
	p := r.Host
	for _, key := range [2]string{"/a", p} {
		listed[key] = true
	}
	if listed[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

// A list of constants only.
var listedConstants = map[string]bool{}

func init() {
	for _, key := range [2]string{"/a", "/b"} {
		listedConstants[key] = true
	}
}

func listedConstantKeys(w http.ResponseWriter, r *http.Request) {
	if p := r.URL.Path; listedConstants[p] {
		requests.WithLabelValues(p).Inc()
	}
}

var filledIn = map[string]bool{}

func fillIn(dst *string, r *http.Request) { *dst = r.Host }

func filledInKeys(w http.ResponseWriter, r *http.Request) {
	var key string
	fillIn(&key, r)
	filledIn[key] = true
	if p := r.Host; filledIn[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}

var assignedLater = map[string]bool{}

func assignedLaterKeys(w http.ResponseWriter, r *http.Request) {
	key := "/a"
	set := func() { key = r.Host }
	set()
	assignedLater[key] = true
	if p := r.Host; assignedLater[p] {
		requests.WithLabelValues(p).Inc() // want `value comes from request Host \(r\.Host\)$`
	}
}
