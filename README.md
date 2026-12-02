# cardinalint

[![CI](https://github.com/getsadzeg/cardinalint/actions/workflows/ci.yml/badge.svg)](https://github.com/getsadzeg/cardinalint/actions/workflows/ci.yml)

A Go linter that catches metrics tagged with client-controlled request data, which let any client run up your monitoring bill.

Each distinct tag value (a Prometheus *label*, an OTel *attribute*) is a new time series, and hosted backends bill per series ([Datadog](https://docs.datadoghq.com/account_management/billing/custom_metrics/), [Grafana Cloud](https://grafana.com/docs/grafana-cloud/billing-and-usage/active-series-and-dpm/)). If a tag comes from the request, any client can add series you pay for. cardinalint finds these tags, even through helpers and across packages.

<img src="docs/demo.gif" width="940" alt="cardinalint on a small net/http middleware: it flags a label set from r.URL.Path and r.Host, flags only Host after the route label switches to r.Pattern, and is quiet once Host has an ignore comment with a reason">

## Use

```sh
go install github.com/getsadzeg/cardinalint/cmd/cardinalint@latest
cardinalint ./...
```

Needs Go 1.26.10+. In GitHub Actions:

```yaml
- uses: actions/setup-go@v6
  with: { go-version: stable }
- run: go install github.com/getsadzeg/cardinalint/cmd/cardinalint@latest
- run: cardinalint ./...
```

## Fix

Tag with the route, not the path: `r.Pattern`, `c.FullPath()`, `mux.CurrentRoute(r).GetPathTemplate()`.

If a value is safe, say why:

```go
requests.WithLabelValues(r.Host).Inc() //cardinalint:ignore Host is pinned by the proxy
```

## Covers

- Prometheus and OpenTelemetry metrics
- net/http, gorilla/mux, chi, gin, echo, fasthttp, fiber, gf, gRPC
- URL path, Host, path parameters, headers, client IP

Not covered: query parameters, bodies, cookies, IDs from your own data. Rare false alarms: a check it can't see (`if r.Host == "x"`), and generic helpers. Ignore those with a reason.

**Metrics behind your own interface:** name the method and the index of its first tag argument:
`cardinalint -sinks='example.com/app/metrics.Recorder.Observe:1' ./...`

`cardinalint help` prints the full rules for `-sinks` and ignore comments.

## golangci-lint

<details><summary>v2 module plugin config</summary>

```yaml
# .custom-gcl.yml
version: v2.15.0
plugins:
  - module: github.com/getsadzeg/cardinalint
    import: github.com/getsadzeg/cardinalint/plugin
    version: latest
```

```yaml
# .golangci.yml
version: "2"
linters:
  enable: [cardinalint]
  settings:
    custom:
      cardinalint:
        type: module
issues:
  max-same-issues: 0
  max-issues-per-linter: 0
```

Build with `golangci-lint custom`, then run `./custom-gcl`.
</details>

## Results

On 46 open-source projects: 21 of 21 known bugs caught, no false alarms on labelled code ([scorecard](corpus/SCORECARD.md)).

## License

[MIT](LICENSE)
