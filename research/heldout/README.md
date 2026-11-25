# Held-out validation set

Hand-labelled metric label call sites in 13 Go repos that the study (`research/study.md`) did not sample. The labels were written on 2026-11-25, before the cardinalint analyzer existed and without reading its code, `testdata/` or `corpus/`. Read-only: shallow sparse clones (`*.go`, `go.mod`). No repository code was built or run.

Files:
- `repos.csv`: one row per candidate repo (13 analyzed, 17 not selected). Same columns as the study, plus `label_callsites_supplement`.
- `callsites.csv`: one row per call site × label. Same columns as the study, plus `v1_in_scope`, `v1_reason` and `sinks_config`. These rows come from the study's 30-site cap.
- `callsites_supplement.csv`: same schema. It holds HTTP/gRPC instrumentation sites beyond the cap (see Selection, step 4).
- `method/`: the annotation sources (`annotations*.txt`, 17 pipe-separated fields), the build scripts, the sample lists, repo metadata (`meta.tsv`), clone SHAs and `clone.sh`.

## Selection

1. **Exclusions.** Every repo in `research/repos.csv` is excluded, along with the study's excluded and sampled repos and the anchors maximhq/bifrost and gofr-dev/gofr.
2. **Systematic stratum (7 repos).** From the study's pool `research/method/search_pool_sorted_by_stars.txt` (213 repos, sorted by stars), take every 30th line starting at line 6 (`awk 'NR%30==6'`). The study took lines 1, 11, 21, and so on, so these lines never overlap with it. The 7 repos are milvus, civitai, storj, any-sync, golang/exp, nextcloud-spreed-signaling and canary-checker. All 7 had label sites, so none were excluded. Their eligibility was re-checked through the GitHub API (`method/meta.tsv`).
3. **Purposive middleware/framework stratum (6 repos).**
   - A fixed list of 56 Go HTTP/RPC frameworks and metrics middlewares was written down (`method/middleware_candidates.txt`), together with a `gh search repos` sweep. The sweep's terms were gin/chi/fiber/fasthttp/gorilla/mux/grpc + prometheus/metrics/otel, with ≥200 stars and pushed on or after 2025-11-25. It only returned repos the study already had, plus squzy, which is not a framework.
   - The list was filtered with the study's rules: ≥200 stars, pushed on or after 2025-11-25, not a fork, not archived, not in the study. Applications, libraries and tools were dropped: gotify, go-swagger, SigNoz, uptrace/uptrace, temporal sdk-go, hashicorp/go-metrics, client_golang, caarlos0/env, uber-go/fx and gin-contrib/pprof.
   - That left 23 eligible repos (`method/middleware_eligible.txt`). All 23 were cloned and the study's extractor was run on each.
   - A repo was selected if it had at least one label sink in an HTTP/RPC request-instrumentation package. Six qualified: grafana/dskit, controller-runtime, goravel/framework, go-micro, dubbo-go and encore.
   - uptrace/opentelemetry-go-extra had sinks only in `otelsql`, so it was not selected. The other 16 had no sites, including gin, echo, chi, fiber, fasthttp and grpc-go.
4. **Call-site discovery and cap.**
   - The study's extractor (`research/method/extract.go`, unchanged) was used, with the same skip rules. For each repo, the first 30 sites in (path, line) order go to `callsites.csv`.
   - The supplement applies only to purposive repos with more than 30 sites: all sites in the packages that instrument incoming server requests, in path order and capped at 30. That means dskit `middleware/` and `server/` (29 sites) and controller-runtime `pkg/webhook/` (4 sites).
   - The supplement exists because the cap rule put no HTTP code from those two repos in the main sample. dskit's first 30 sites are all in `cache/`.

## Labelling

- The schema and category values follow the study.
- `unbounded` is used only with a concrete reason, written in `reason`. Anything else that is not known to be bounded is labelled `unclear`.
- `v1_in_scope=true` only when the origin is the URL path or the Host header of an incoming request in net/http, gorilla, chi, gin, echo, fasthttp, fiber or gf, and it reaches a Prometheus or OTel label within one package or across an interface. `sinks_config` holds the wrapper config the analyzer would need.
- Two goravel rows are near-scope but marked `false`. In both, the Host or path reaches the label only through goravel's own `contracts/http.ContextRequest` interface, whose gin/fiber driver lives in another module. For these two rows, `sinks_config` holds a `source-config:` entry naming the interface method that would have to be configured as a source.

## Counts

| | Main (cap) | Supplement |
|---|---|---|
| Repos | 13 | 2 |
| Call sites in total (extractor) | 1,780 | — |
| Call sites labelled | 195 | 33 |
| Rows | 229 | 48 |
| Rows: bounded / unclear / unbounded | 198 / 20 / 11 | 39 / 4 / 5 |
| Sites (worst verdict): bounded / unclear / unbounded | 174 / 16 / 5 | 24 / 4 / 5 |
| Rows with `v1_in_scope=true` | **0** | **0** |

Per-repo totals and labelled counts are in `repos.csv`.

Main rows by origin:
- config/startup value 74
- constant/literal 62
- bounded internal value 48
- raw request data 15
- error text 12
- external-system data 9
- unknown 5
- route template 2
- ID 2

## Unbounded findings (8 distinct, 10 sites, 4 repos)

1. **goravel/framework `server.address` = `req.Host()`.** In the OTel HTTP server middleware, 2 sites. v1_in_scope: **no**, because Host arrives through goravel's interface and the driver is in another module (`source-config` noted). [origin](https://github.com/goravel/framework/blob/9193b0c282e15d3faced6c4876be0713b4b31a3a/telemetry/instrumentation/http/middleware.go#L165), [sink](https://github.com/goravel/framework/blob/9193b0c282e15d3faced6c4876be0713b4b31a3a/telemetry/instrumentation/http/middleware.go#L211)
2. **goravel/framework `client.address` = `req.Ip()`.** Same 2 sites. v1_in_scope: no (client IP). [origin](https://github.com/goravel/framework/blob/9193b0c282e15d3faced6c4876be0713b4b31a3a/telemetry/instrumentation/http/middleware.go#L166)
3. **goravel/framework `user_agent.original` = User-Agent header.** Same 2 sites. v1_in_scope: no. [origin](https://github.com/goravel/framework/blob/9193b0c282e15d3faced6c4876be0713b4b31a3a/telemetry/instrumentation/http/middleware.go#L167)
4. **goravel/framework `url.scheme` = X-Forwarded-Proto header, copied verbatim.** Same 2 sites. v1_in_scope: no. [origin](https://github.com/goravel/framework/blob/9193b0c282e15d3faced6c4876be0713b4b31a3a/telemetry/instrumentation/http/middleware.go#L158)
5. **go-micro `service`.** It is the client-sent Micro-Service header (`codec.Message.Target`). The default router validates only `Endpoint` before the handler wrappers run. 2 sites. v1_in_scope: no (RPC header). [origin](https://github.com/micro/go-micro/blob/0eeeb8def7a64d44ae8425df5eea2b46d768b3f0/server/rpc_router.go#L224), [sink](https://github.com/micro/go-micro/blob/0eeeb8def7a64d44ae8425df5eea2b46d768b3f0/wrapper/monitoring/prometheus/wrapper.go#L87)
6. **any-sync `rpc`.** The drpc method name sent by the client. The metric wrapper is the outer handler and records the label in a `defer`, including for names the mux rejects. The only check is `utf8.ValidString`. 1 site. v1_in_scope: no (drpc). [origin](https://github.com/anyproto/any-sync/blob/1b62c46ba259a3e86f1bf512ceef50a4bd7526e5/metric/drpc.go#L16), [sink](https://github.com/anyproto/any-sync/blob/1b62c46ba259a3e86f1bf512ceef50a4bd7526e5/metric/drpc.go#L20)

Supplement:

7. **dskit gRPC stats handler `method` = `RPCTagInfo.FullMethodName`.** grpc-go calls `TagRPC` with the client's `:path` before it checks that the method is registered (grpc-go `server.go` handleStream, checked at grpc-go 56eb193; dskit pins v1.85.0). The handler is on by default (`server.grpc.stats-tracking-enabled=true`). 3 sites. v1_in_scope: no (grpc is not in the v1 source list). [origin](https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/middleware/grpc_stats.go#L66), [sink](https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/middleware/grpc_stats.go#L71)
8. **dskit `request_cluster_validation_label`.** The cluster header (HTTP) or metadata (gRPC) value the client sent. It is recorded only when it is *not* in the allowed list. 2 sites. v1_in_scope: no (a header other than Host). [HTTP origin](https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/clusterutil/clusterutil.go#L71), [HTTP sink](https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/middleware/http_cluster.go#L189), [gRPC sink](https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/middleware/grpc_cluster.go#L135)

**Not unbounded:**
- dskit's HTTP `route` label uses the RouteInjector template, with "other" or "notfound" for unmatched requests.
- controller-runtime's `webhook` label is the registration path.
- goravel's `http.route` falls back to `req.Path()` when there is no template. It is `unclear` because whether 404s reach the middleware depends on the external driver.

## Limitations

- **No row is v1-in-scope.** The set cannot measure v1 recall as v1 is defined. The closest rows are goravel's Host and path, which come through a framework interface.
- **The extractor misses some sinks.**
  - It matches only the package name `metric` for OTel, so aliased imports are missed. grpc-go imports `otelmetric` and shows 0 sites.
  - It finds `With(lbl)` only when the argument text contains "label" or is a literal.
  - The repos marked "0 sites" may therefore set labels the extractor does not see.
- The middleware stratum is purposive, and its candidate list was written by hand.
- The first-30 cap puts the main sample in a few directories: dskit `cache/`, milvus `cdc`/`bulkimport`, and controller-runtime `internal/controller`.
- There was one annotator and no second rater. Some origins were traced to representative callers (the `reason` column says so).
- **Some rows depend on code outside the repo:**
  - goravel's drivers
  - grpc-go behavior, checked at HEAD rather than at dskit's pinned version
  - whether dubbo-go protocols reject unknown methods before the metrics filter, which was not verified
- Five of the 13 repos contribute 6 or fewer sites each. The labelled sites are dominated by civitai, milvus, spreed, dskit, controller-runtime and canary-checker.
