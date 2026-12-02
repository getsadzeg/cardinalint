# cardinalint corpus scorecard

Generated 2026-12-02T06:08:31Z from cardinalint `9b77bf1` by `go run ./corpus/score`.

The sets are scored separately. **Study**: the study's repos plus the anchors; the analyzer is developed against it. **Held-out**: repos labelled before the analyzer existed (`research/heldout/`); it is only scored, never used for tuning.

A label is caught when a warning at its call names every expression its value is read from (`origins.json`, `origins_heldout.json`). Expressions are compared as text, so reads of the same expression count as one; with several labels in one slice or map, the warning doesn't say which of them holds which value. Warnings at calls without recorded origins are judged as a whole.

| | Study set | Held-out set |
|---|---|---|
| In-scope unbounded labels caught | **19 / 19** | **2 / 2** |
| In-scope rows that can't be scored | 1 | 0 |
| False alarms: warnings that name the value of a bounded label (target 0) | **0** | **0** |
| Wrong values: warnings that name a value no label of the call holds (target 0) | **1** | **0** |
| Flags on unclear labels (review) | 6 | 0 |
| Flags on out-of-scope unbounded labels | 0 | 0 |
| Flags on unlabeled call sites (review) | 0 | 0 |
| Repos loaded cleanly / with errors / failed | 29 / 2 / 2 | 12 / 0 / 1 |

## Study set

### In-scope unbounded labels (19)

- caught `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:38 `server.address (ghttp server)` (S107): incoming ghttp Request.Host; crosses the gmetric interface, caught at the ghttp call via -sinks [named at net/ghttp/ghttp_server_metric.go:215, net/ghttp/ghttp_server_metric.go:219, net/ghttp/ghttp_server_metric.go:237, net/ghttp/ghttp_server_metric.go:238, net/ghttp/ghttp_server_metric.go:242, net/ghttp/ghttp_server_metric.go:247; further calls of this sink: 6] [can't be told apart from: server.port (ghttp server)]
- caught `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:38 `http.route (ghttp server)` (S109): ghttp Router.Uri with raw URL.Path fallback; crosses the gmetric interface, caught at the ghttp call via -sinks [named at net/ghttp/ghttp_server_metric.go:215, net/ghttp/ghttp_server_metric.go:219, net/ghttp/ghttp_server_metric.go:237, net/ghttp/ghttp_server_metric.go:238, net/ghttp/ghttp_server_metric.go:242, net/ghttp/ghttp_server_metric.go:247; further calls of this sink: 6]
- caught `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:71 `server.address (ghttp server)` (S108): incoming ghttp Request.Host; crosses the gmetric interface, caught at the ghttp call via -sinks [named at net/ghttp/ghttp_server_metric.go:252; further calls of this sink: 1] [can't be told apart from: server.port (ghttp server)]
- caught `labstack/echo-contrib` echoprometheus/prometheus.go:287 `host` (S19): incoming c.Request().Host (same function)
- caught `labstack/echo-contrib` echoprometheus/prometheus.go:287 `url` (S23): echo c.Path() with raw URL.Path fallback for unmatched routes (same function)
- caught `labstack/echo-contrib` echoprometheus/prometheus.go:292 `host` (S20): incoming c.Request().Host (same function)
- caught `labstack/echo-contrib` echoprometheus/prometheus.go:292 `url` (S24): echo c.Path() with raw URL.Path fallback for unmatched routes (same function)
- caught `labstack/echo-contrib` echoprometheus/prometheus.go:297 `host` (S21): incoming c.Request().Host (same function)
- caught `labstack/echo-contrib` echoprometheus/prometheus.go:297 `url` (S25): echo c.Path() with raw URL.Path fallback for unmatched routes (same function)
- caught `labstack/echo-contrib` echoprometheus/prometheus.go:302 `host` (S22): incoming c.Request().Host (same function)
- caught `labstack/echo-contrib` echoprometheus/prometheus.go:302 `url` (S26): echo c.Path() with raw URL.Path fallback for unmatched routes (same function)
- caught `zsais/go-gin-prometheus` middleware.go:491 `url` (S3): incoming gin c.Request.URL.Path via the default ReqCntURLLabelMappingFn closure (same package)
- caught `zsais/go-gin-prometheus` middleware.go:503 `host` (S8): incoming c.Request.Host copied verbatim (same function)
- caught `zsais/go-gin-prometheus` middleware.go:503 `url` (S9): incoming gin c.Request.URL.Path via the default ReqCntURLLabelMappingFn closure (same package)
- caught `maximhq/bifrost` plugins/telemetry/main.go:968 `path` (A7): incoming fasthttp ctx.Path() copied verbatim (same package: map, then slice/variadic)
- caught `maximhq/bifrost` plugins/telemetry/main.go:969 `path` (A11): incoming fasthttp ctx.Path() copied verbatim (same package: map, then slice/variadic)
- caught `maximhq/bifrost` plugins/telemetry/utils.go:72 `path` (A15): incoming fasthttp ctx.Path() copied verbatim (same package: map, then slice/variadic) [named at plugins/telemetry/utils.go:72; further calls of this sink: 2]
- caught `gofr-dev/gofr` pkg/gofr/http/middleware/metrics.go:155 `path` (A1): incoming r.URL.Path fallback (same function) into attribute.String in the fast path; needs -sinks for the metricsAttrer interface (attrs from arg index 3)
- caught `gofr-dev/gofr` pkg/gofr/http/middleware/metrics.go:161 `path` (A4): incoming r.URL.Path fallback (same function); needs -sinks for the metrics interface (labels from arg index 3)

### In-scope rows that can't be scored (1)

- not scored `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:71 `http.route (ghttp server)` (S110): ghttp Router.Uri with raw URL.Path fallback; crosses the gmetric interface, caught at the ghttp call via -sinks [the label is not recorded at this sink: the only ghttp call that reaches otelmetric_util.go:71 is the histogram Record at ghttp_server_metric.go:252, whose attributes GetMetricOptionForRequestDurationByMap (line 121) limits to server.address and server.port]

### Other in-scope rows (bounded must stay quiet; unclear for review) (17)

- quiet `ansrivas/fiberprometheus` middleware.go:289 `path` (S40 bounded): fiber c.Route().Path in middleware (bounded), with a raw c.Path() fallback that is guarded by membership in registeredRoutes built from app.GetRoutes(); must not be flagged
- quiet `ansrivas/fiberprometheus` middleware.go:295 `path` (S41 bounded): fiber c.Route().Path in middleware (bounded), with a raw c.Path() fallback that is guarded by membership in registeredRoutes built from app.GetRoutes(); must not be flagged
- quiet `gofiber/contrib` v3/otel/metrics.go:192 `http.route` (S60 bounded): fiber v3 c.Route().Path in middleware (bounded) via routePattern(), which also returns "" unless c.Matched() and the route has handlers; must not be flagged
- quiet `gofiber/contrib` v3/otel/metrics.go:205 `http.route` (S61 bounded): fiber v3 c.Route().Path in middleware (bounded) via routePattern(), which also returns "" unless c.Matched() and the route has handlers; must not be flagged
- quiet `gofiber/contrib` v3/prometheus/prometheus.go:103 `path` (S78 bounded): fiber v3 c.Route().Path in middleware (bounded) via pathLabel(), which also returns the configured unmatched constant unless c.Matched() and the route has handlers; must not be flagged
- quiet `gofiber/contrib` v3/prometheus/prometheus.go:1122 `path` (S79 bounded): fiber v3 c.Route().Path in middleware (bounded) via pathLabel(), which also returns the configured unmatched constant unless c.Matched() and the route has handlers; must not be flagged
- quiet `gofiber/contrib` v3/prometheus/prometheus.go:1125 `path` (S80 bounded): fiber v3 c.Route().Path in middleware (bounded) via pathLabel(), which also returns the configured unmatched constant unless c.Matched() and the route has handlers; must not be flagged
- quiet `gofiber/contrib` v3/prometheus/prometheus.go:1130 `path` (S81 bounded): fiber v3 c.Route().Path in middleware (bounded) via pathLabel(), which also returns the configured unmatched constant unless c.Matched() and the route has handlers; must not be flagged
- flagged `restic/rest-server` metrics.go:71 `repo` (S236 unclear): incoming URL.Path via same-package splitURLPath (study verdict unclear: one series per repository)
- flagged `restic/rest-server` metrics.go:72 `repo` (S237 unclear): incoming URL.Path via same-package splitURLPath (study verdict unclear: one series per repository)
- flagged `restic/rest-server` metrics.go:74 `repo` (S238 unclear): incoming URL.Path via same-package splitURLPath (study verdict unclear: one series per repository)
- flagged `restic/rest-server` metrics.go:75 `repo` (S239 unclear): incoming URL.Path via same-package splitURLPath (study verdict unclear: one series per repository)
- flagged `restic/rest-server` metrics.go:77 `repo` (S240 unclear): incoming URL.Path via same-package splitURLPath (study verdict unclear: one series per repository)
- flagged `restic/rest-server` metrics.go:78 `repo` (S241 unclear): incoming URL.Path via same-package splitURLPath (study verdict unclear: one series per repository)
- quiet `maximhq/bifrost` plugins/telemetry/main.go:968 `<customLabels>` (A10 unclear): incoming fasthttp request header values collected in collectPrometheusKeyValues (same package: map, then slice/variadic); unclear because only label names listed in the custom_labels config are emitted
- quiet `maximhq/bifrost` plugins/telemetry/main.go:969 `<customLabels>` (A14 unclear): incoming fasthttp request header values collected in collectPrometheusKeyValues (same package: map, then slice/variadic); unclear because only label names listed in the custom_labels config are emitted
- quiet `maximhq/bifrost` plugins/telemetry/utils.go:72 `<customLabels>` (A18 unclear): incoming fasthttp request header values collected in collectPrometheusKeyValues (same package: map, then slice/variadic); unclear because only label names listed in the custom_labels config are emitted

### False alarms (value of a bounded label named) (0)

None.

### Wrong values (no label of the call holds the value) (1)

- `gogf/gf` net/ghttp/ghttp_server_metric.go:252: unbounded metric label: value comes from request Host (r.Host), request URL path (r.URL.Path) (sink contrib/metric/otelmetric/otelmetric_util.go:71) [value: r.URL.Path]

### Flags on unclear labels (6)

- `restic/rest-server` metrics.go:71: unbounded metric label: value comes from request URL path (r.URL.Path), request header (r.Header.Get(s.ProxyAuthUsername)) [value: r.URL.Path, r.Header.Get(s.ProxyAuthUsername)] [labels: repo, user]
- `restic/rest-server` metrics.go:72: unbounded metric label: value comes from request URL path (r.URL.Path), request header (r.Header.Get(s.ProxyAuthUsername)) [value: r.URL.Path, r.Header.Get(s.ProxyAuthUsername)] [labels: repo, user]
- `restic/rest-server` metrics.go:74: unbounded metric label: value comes from request URL path (r.URL.Path), request header (r.Header.Get(s.ProxyAuthUsername)) [value: r.URL.Path, r.Header.Get(s.ProxyAuthUsername)] [labels: repo, user]
- `restic/rest-server` metrics.go:75: unbounded metric label: value comes from request URL path (r.URL.Path), request header (r.Header.Get(s.ProxyAuthUsername)) [value: r.URL.Path, r.Header.Get(s.ProxyAuthUsername)] [labels: repo, user]
- `restic/rest-server` metrics.go:77: unbounded metric label: value comes from request URL path (r.URL.Path), request header (r.Header.Get(s.ProxyAuthUsername)) [value: r.URL.Path, r.Header.Get(s.ProxyAuthUsername)] [labels: repo, user]
- `restic/rest-server` metrics.go:78: unbounded metric label: value comes from request URL path (r.URL.Path), request header (r.Header.Get(s.ProxyAuthUsername)) [value: r.URL.Path, r.Header.Get(s.ProxyAuthUsername)] [labels: repo, user]

### Flags on out-of-scope unbounded labels (0)

None.

### Flags on unlabeled call sites (0)

None.

### Repos

| Repo | Status | Caught/in-scope | Diagnostics | Seconds |
|---|---|---|---|---|
| ansrivas/fiberprometheus | ok | 0/0 | 0 | 5 |
| anywherelan/awl | ok | 0/0 | 0 | 12 |
| beego/beego | ok | 0/0 | 0 | 2 |
| cerbos/cerbos | errors | 0/0 | 0 | 8 |
| criyle/go-judge | ok | 0/0 | 0 | 6 |
| element-hq/dendrite | ok | 0/0 | 0 | 13 |
| fission/fission | ok | 0/0 | 0 | 29 |
| go-kratos/kratos | ok | 0/0 | 0 | 2 |
| gofiber/contrib | ok | 0/0 | 0 | 3 |
| gogf/gf | ok | 3/3 | 7 | 8 |
| grafana/tempo | ok | 0/0 | 0 | 35 |
| grafana/tns | ok | 0/0 | 0 | 4 |
| grpc-ecosystem/go-grpc-middleware | ok | 0/0 | 0 | 2 |
| kalbasit/ncps | failed | 0/0 | 0 | 6 |
| kubernetes/kubernetes | ok | 0/0 | 0 | 32 |
| labstack/echo-contrib | ok | 8/8 | 4 | 1 |
| matrixorigin/matrixone | failed | 0/0 | 0 | 20 |
| mulgadc/spinifex | ok | 0/0 | 0 | 23 |
| open-telemetry/opentelemetry-go-contrib | ok | 0/0 | 0 | 2 |
| owenthereal/upterm | ok | 0/0 | 0 | 2 |
| redis/go-redis | ok | 0/0 | 0 | 4 |
| restic/rest-server | ok | 0/0 | 6 | 0 |
| SaiDotFun/nibiru | ok | 0/0 | 0 | 3 |
| scionproto/scion | ok | 0/0 | 0 | 5 |
| sei-protocol/sei-chain | errors | 0/0 | 0 | 27 |
| SpecterOps/BloodHound | ok | 0/0 | 0 | 9 |
| thanos-io/thanos | ok | 0/0 | 0 | 23 |
| TheLunarCompany/lunar | ok | 0/0 | 0 | 10 |
| ytsaurus/ytsaurus | ok | 0/0 | 0 | 4 |
| zeromicro/go-zero | ok | 0/0 | 0 | 4 |
| zsais/go-gin-prometheus | ok | 3/3 | 2 | 4 |
| maximhq/bifrost (anchor) | ok | 3/3 | 3 | 16 |
| gofr-dev/gofr (anchor) | ok | 2/2 | 2 | 10 |

### Load and type errors

- `cerbos/cerbos` module `.` (exit 1), 1 error line(s):
  - `internal/storage/hub/conf_test.go:120:8: undefined: hub.ClearEnvVars`
- `kalbasit/ncps` module `.` (exit 1), 18 error line(s):
  - note (repos.json): Known load failure: pkg/database uses github.com/mattn/go-sqlite3 types that exist only in its cgo files, so with CGO_ENABLED=0 all three analyzed packages are ill-typed and skipped (29 bounded/unclear rows, no in-scope findings).
  - `pkg/database/errors.go:20:24: undefined: sqlite3.Error`
  - `pkg/database/errors.go:23:36: undefined: sqlite3.ErrBusy`
  - `pkg/database/errors.go:24:30: undefined: sqlite3.ErrLocked`
  - `pkg/database/errors.go:25:30: undefined: sqlite3.ErrProtocol`
  - `pkg/database/errors.go:58:24: undefined: sqlite3.Error`
  - `pkg/database/errors.go:60:36: undefined: sqlite3.ErrConstraint`
  - `pkg/database/errors.go:20:24: undefined: sqlite3.Error`
  - `pkg/database/errors.go:23:36: undefined: sqlite3.ErrBusy`
  - `pkg/database/errors.go:24:30: undefined: sqlite3.ErrLocked`
  - `pkg/database/errors.go:25:30: undefined: sqlite3.ErrProtocol`
  - … 8 more in scorecard.json
- `matrixorigin/matrixone` module `.` (exit 1), 10 error line(s):
  - note (repos.json): Known load failure: pkg/cdc depends on matrixone cgo packages (pkg/common/malloc, bloomfilter, docfilter) whose C libraries are built by the repo Makefile; with CGO_ENABLED=0 pkg/cdc is ill-typed and skipped (no in-scope findings).
  - `pkg/common/mpool/mpool.go:1916:54: undefined: malloc.SimpleCAllocator`
  - `pkg/common/mpool/mpool.go:1921:16: undefined: malloc.NewSimpleCAllocator`
  - `github.com/unum-cloud/usearch/golang: build constraints exclude all Go files in $GOMODCACHE/github.com/cpegeric/usearch/golang@v0.0.0-20261026183644-b1f5768c8466`
  - `pkg/monlp/tokenizer/jieba.go:29:18: undefined: gojieba.Jieba`
  - `pkg/monlp/tokenizer/jieba.go:47:49: undefined: gojieba.Jieba`
  - `pkg/monlp/tokenizer/jieba.go:54:17: undefined: gojieba.NewJieba`
  - `pkg/monlp/tokenizer/jieba.go:217:53: undefined: gojieba.DefaultMode`
  - `github.com/yalue/onnxruntime_go: build constraints exclude all Go files in $GOMODCACHE/github.com/yalue/onnxruntime_go@v1.31.0`
  - `github.com/uber/h3-go/v4: build constraints exclude all Go files in $GOMODCACHE/github.com/uber/h3-go/v4@v4.5.0`
  - `github.com/matrixorigin/matrixone/pkg/vectorindex/usearchex: build constraints exclude all Go files in pkg/vectorindex/usearchex`
- `sei-protocol/sei-chain` module `.` (exit 1), 4 error line(s):
  - note (repos.json): Known partial load failure: app and evmrpc depend on CosmWasm wasmvm, which is cgo-only (wasmvm.NewVM), so with CGO_ENABLED=0 those two packages are skipped; the other seven load (no in-scope findings).
  - `sei-wasmd/x/wasm/keeper/keeper.go:109:24: undefined: wasmvm.NewVM`
  - `sei-wasmd/x/wasm/keeper/keeper.go:113:27: undefined: wasmvm.NewVM`
  - `sei-wasmd/x/wasm/keeper/keeper.go:109:24: undefined: wasmvm.NewVM`
  - `sei-wasmd/x/wasm/keeper/keeper.go:113:27: undefined: wasmvm.NewVM`

## Held-out set

### In-scope unbounded labels (2)

- caught `grafana/dskit` middleware/grpc_cluster.go:135 `request_cluster_validation_label` (HS2): gRPC incoming metadata read in package clusterutil (GetClusterFromIncomingContext) and returned to middleware (cross-package concrete call); recorded only when not in the allowed list
- caught `grafana/dskit` middleware/http_cluster.go:189 `request_cluster_validation_label` (HS21): net/http request header read in package clusterutil (GetClusterFromRequest) and returned to middleware (cross-package concrete call); recorded only when not in the allowed list

### In-scope rows that can't be scored (0)

None.

### Other in-scope rows (bounded must stay quiet; unclear for review) (0)

None.

### False alarms (value of a bounded label named) (0)

None.

### Wrong values (no label of the call holds the value) (0)

None.

### Flags on unclear labels (0)

None.

### Flags on out-of-scope unbounded labels (0)

None.

### Flags on unlabeled call sites (0)

None.

### Repos

| Repo | Status | Caught/in-scope | Diagnostics | Seconds |
|---|---|---|---|---|
| anyproto/any-sync | ok | 0/0 | 0 | 1 |
| apache/dubbo-go | ok | 0/0 | 0 | 3 |
| civitai/civitai | ok | 0/0 | 0 | 2 |
| encoredev/encore | ok | 0/0 | 0 | 5 |
| flanksource/canary-checker | ok | 0/0 | 0 | 62 |
| golang/exp | ok | 0/0 | 0 | 1 |
| goravel/framework | ok | 0/0 | 0 | 4 |
| grafana/dskit | ok | 2/2 | 2 | 2 |
| kubernetes-sigs/controller-runtime | ok | 0/0 | 0 | 15 |
| micro/go-micro | ok | 0/0 | 0 | 1 |
| milvus-io/milvus | failed | 0/0 | 0 | 35 |
| storj/storj | ok | 0/0 | 0 | 0 |
| strukturag/nextcloud-spreed-signaling | ok | 0/0 | 0 | 5 |

### Load and type errors

- `milvus-io/milvus` module `.` (exit 1), 157 error line(s):
  - note (repos.json): Held-out. Known partial load failure: internal/storagev2/packed is cgo-only (milvus-storage C++ FFI), so with CGO_ENABLED=0 cmd/milvus, internal/coordinator and internal/datacoord/bulkimport are ill-typed and skipped (21 bounded rows); internal/cdc/replication/replicatestream loads (no in-scope rows).
  - `package github.com/milvus-io/milvus/cmd/milvus`
  - `imports github.com/milvus-io/milvus/cmd/roles`
  - `imports github.com/milvus-io/milvus/cmd/components`
  - `imports github.com/milvus-io/milvus/internal/distributed/querynode`
  - `imports github.com/milvus-io/milvus/internal/querynodev2`
  - `imports github.com/milvus-io/milvus/internal/util/textmatch: build constraints exclude all Go files in internal/util/textmatch`
  - `package github.com/milvus-io/milvus/cmd/milvus`
  - `imports github.com/milvus-io/milvus/cmd/roles`
  - `imports github.com/milvus-io/milvus/pkg/v3/util/symbolizer`
  - `imports github.com/benesch/cgosymbolizer`
  - … 147 more in scorecard.json
