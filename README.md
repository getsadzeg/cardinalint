# cardinalint

A Go analyzer that reports metric labels whose values the client controls. Every distinct label value creates a new time series. A label set from the raw URL path, the Host header or a path parameter lets any client create series without limit (scanners alone send thousands of distinct paths), which can exhaust the memory of the process and of the metrics backend. cardinalint traces values of incoming requests through locals, maps, slices, struct fields, closures and helper functions across packages to the label arguments of metric calls.

## Example

A request-metrics middleware shaped like the one [maximhq/bifrost](https://github.com/maximhq/bifrost/blob/5de1545c70a1fd2aa0a96873fdfa0022508d249f/plugins/telemetry/utils.go#L35) had: the path goes into a map, the map becomes an ordered slice, and the slice becomes the label values.

```go
func labelValues(names []string, kv map[string]string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = kv[n]
	}
	return out
}

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		kv := map[string]string{"path": r.URL.Path, "method": r.Method}
		requests.WithLabelValues(labelValues([]string{"path", "method"}, kv)...).Inc()
	})
}
```

```
$ cardinalint ./...
middleware.go:23:27: unbounded metric label: value comes from request URL path (r.URL.Path)
```

Fix: label with the matched route pattern, which is bounded by the routes you register.

```go
		kv := map[string]string{"path": r.Pattern, "method": r.Method}
```

## Install and run

```sh
go install github.com/getsadzeg/cardinalint/cmd/cardinalint@latest

cardinalint ./...                                  # runs go vet with cardinalint
go vet -vettool=$(command -v cardinalint) ./...    # the same
```

Packages are analyzed one per process and cached, so memory stays low. The first run compiles dependencies, like `go build`. The code must compile. Test files are not read. The exit code is 1 when there are warnings or errors (0 with `-json` when there are only warnings).

### golangci-lint (v2 module plugin)

`.custom-gcl.yml`:

```yaml
version: v2.15.0
plugins:
  - module: github.com/getsadzeg/cardinalint
    import: github.com/getsadzeg/cardinalint/plugin
    version: latest
```

`.golangci.yml`:

```yaml
version: "2"
linters:
  enable:
    - cardinalint
  settings:
    custom:
      cardinalint:
        type: module
        settings:
          sinks: # optional, same format as -sinks
            - example.com/app/metrics.Recorder.Observe:1
issues: # for all linters
  max-same-issues: 0
  max-issues-per-linter: 0
```

Then `golangci-lint custom` builds `./custom-gcl`, which you run instead of `golangci-lint run`. By default golangci-lint hides issues after the third with the same text and after 50 per linter; the two `max-` settings above show all of them. It also keeps one issue per line; set `issues.uniq-by-line: false` to see a finding and a directive warning on the same line.

## Wrapper sinks (`-sinks`)

Many codebases record metrics through their own interface or helper. If the label values reach a concrete function, cardinalint follows it on its own. An interface method, or a function you want treated as a sink without analyzing its body, needs to be declared:

```sh
cardinalint -sinks='example.com/app/metrics.Recorder.Observe:1,example.com/app/metrics.Emit:2' ./...
```

Each entry is `<importpath>.<Func>:<argIndex>` or `<importpath>.<Type>.<Method>:<argIndex>`. `argIndex` is the 0-based index of the first label parameter, not counting the receiver; that argument and all after it (variadic included) are label values. `Type` can be an interface, or a type that embeds the interface or type declaring the method. A call is reported at the call to the wrapper.

## Suppression

```go
//cardinalint:ignore admin server, paths are fixed by the proxy
requests.WithLabelValues(r.URL.Path).Inc()

requests.WithLabelValues(r.Host).Inc() //cardinalint:ignore Host is pinned by the load balancer
```

The directive covers one statement or declaration: the one it is in or trails, or, on a line of its own, the one right below it. Bodies (of `if`, `for`, `switch` and functions) and the members of a grouped declaration need their own. A reason is required: `//cardinalint:ignore` without one does not suppress, and is reported.

## What v1 covers

- **Sources** (values of incoming server requests): raw path, URL and Host; path parameter values; every request header and gRPC incoming metadata; the client IP. Frameworks: net/http, gorilla/mux, chi, gin, echo, fasthttp, fiber, gf.
- **Bounded**: route templates (`r.Pattern`, `c.FullPath()`, `mux.CurrentRoute(r).GetPathTemplate()`, ...), path parameter names, response headers, and bools or lengths derived from a source. A value that a `switch` or a normalizer function maps to constants stays quiet.
- **Not reported, but not bounded**: the HTTP method. Go's server accepts any method name a client invents, so map `r.Method` to the methods you know before you use it as a label.
- **Sinks**: Prometheus client_golang vector methods (`WithLabelValues`, `With`, `GetMetricWith*`, `(Must)CurryWith`) and const metrics; OTel `metric.WithAttributes` / `WithAttributeSet` passed to an instrument's `Add` or `Record`; `-sinks` wrappers. Span attributes are not sinks.

False alarms are rare but possible: cardinalint can't always see that a value was checked. Use a suppression with a reason for them.

Not covered: query parameters, request bodies, domain IDs, `err.Error()`, RPC method names, values of outgoing (client) requests, and flows through interface methods without a `-sinks` entry.
