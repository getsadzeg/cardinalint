# cardinalint

[![CI](https://github.com/getsadzeg/cardinalint/actions/workflows/ci.yml/badge.svg)](https://github.com/getsadzeg/cardinalint/actions/workflows/ci.yml)

A Go analyzer that reports metric labels whose values the client controls. Every distinct label value creates a new time series. A label set from the raw URL path, the Host header or a path parameter lets any client create series without limit (scanners alone send thousands of distinct paths), which can exhaust the memory of the process and of the metrics backend. cardinalint traces values of incoming requests through locals, maps, slices, struct fields, closures and helper functions across packages to the label arguments of metric calls.

<img src="docs/demo.gif" width="940" alt="cardinalint on a small net/http middleware: it flags a label set from r.URL.Path and r.Host, flags only Host after the route label switches to r.Pattern, and is quiet once Host has an ignore comment with a reason">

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

It needs Go 1.26.10 or newer and checks that before it starts. `go vet -vettool` doesn't check: with Go 1.26.0 it can lose warnings.

As with `go vet`:
- The first run compiles dependencies. Later runs use the build cache.
- A package is skipped, with an error, if it or its tests don't compile. Test files are not analyzed.
- A package with a missing import stops the run.
- `-json` prints one object per package, and exits with 0 even if there are warnings. Otherwise warnings exit with 1.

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

Many codebases record metrics through their own interface or helper. If the label values reach a concrete function, cardinalint follows it on its own; into another package, only as an argument, not as a field of a struct argument. An interface method, or a function you want treated as a sink without analyzing its body, needs to be declared:

```sh
cardinalint -sinks='example.com/app/metrics.Recorder.Observe:1,example.com/app/metrics.Emit:2' ./...
```

Each entry is `<importpath>.<Func>:<argIndex>` or `<importpath>.<Type>.<Method>:<argIndex>`. `argIndex` is the 0-based index of the first label parameter, not counting the receiver; that argument and all after it (variadic included) are label values. `Type` can be an interface, or a type that embeds the interface or type declaring the method. A call is reported at the call to the wrapper. An entry that names nothing is reported in its package and at the imports of it (a missing type only in its own package); an ignore comment at one import hides it in that package, such as for a function declared only on another OS.

## Suppression

```go
//cardinalint:ignore admin server, paths are fixed by the proxy
requests.WithLabelValues(r.URL.Path).Inc()

requests.WithLabelValues(r.Host).Inc() //cardinalint:ignore Host is pinned by the load balancer
```

The directive covers one statement or declaration: the one it is in or trails, or, on a line of its own, the one right below it. Bodies (of `if`, `for`, `switch` and functions) and the members of a grouped declaration need their own, unless they lie wholly on the directive's line or on the first line of what it covers, like a one-line function literal. A reason is required: `//cardinalint:ignore` without one does not suppress, and is reported.

## What v1 covers

- **Sources** (values of incoming server requests): raw path, URL and Host; path parameter values; request headers (not cookies, `BasicAuth`, trailers, or a `Header.Clone()` copy) and gRPC incoming metadata; the client IP. Frameworks: net/http, gorilla/mux, chi, gin, echo, fasthttp, fiber, gf.
- **Bounded**: route templates (`r.Pattern`, `c.FullPath()`, `mux.CurrentRoute(r).GetPathTemplate()`, ...), path parameter names, response headers, and bools or lengths derived from a source. A value that a `switch` or a normalizer function maps to constants stays quiet.
- **Not reported, but not bounded**: the HTTP method. Go's server accepts any method name a client invents, so map `r.Method` to the methods you know before you use it as a label.
- **Sinks**: Prometheus client_golang vector methods (`WithLabelValues`, `With`, `GetMetricWith*`, `(Must)CurryWith`) and const metrics; OTel `metric.WithAttributes` / `WithAttributeSet` passed to an instrument's `Add` or `Record`; `-sinks` wrappers. Span attributes are not sinks.

False alarms are rare but possible: cardinalint can't always see that a value was checked (`if r.Host == "example.com"` followed by reading `r.Host` again), and a generic helper mixes the values of its callers. Use a suppression with a reason for them.

Not covered: query parameters, request bodies, domain IDs, `err.Error()`, RPC method names, values of outgoing (client) requests, and flows through interface methods without a `-sinks` entry.

## How well it does

It is scored on 46 pinned open-source projects with hand-labelled metric calls ([corpus](corpus/README.md), [scorecard](corpus/SCORECARD.md)):

- **Study set**, which it was developed against: 19 of 19 unbounded labels caught, on 13 lines of 5 projects. One more can't be scored.
- **Held-out set**, labelled before it existed: 2 of 2, on 2 lines of 1 project. That is too few to say much.
- **No false alarms** on labels marked bounded. One warning also names a value that isn't recorded at that call. One label (6 calls) that was first marked bounded, and gets a warning, now counts as unclear.

These are the labels v1 covers: the study found 43 unbounded labels in all, the held-out set 16. Three projects don't compile without cgo and aren't analyzed, nor are a few packages of two more (cerbos, sei-chain).

## License

[MIT](LICENSE)
