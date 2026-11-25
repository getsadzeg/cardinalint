# cardinalint corpus scorecard

Generated 2026-11-25T16:40:31Z from cardinalint `a05e733` by `go run ./corpus/score`.

The sets are scored separately. **Study**: the study's repos plus the anchors; the analyzer is developed against it. **Held-out**: repos labelled before the analyzer existed (`research/heldout/`); it is only scored, never used for tuning.

| | Study set | Held-out set |
|---|---|---|
| In-scope unbounded findings caught | **14 / 20** | **2 / 2** |
| False alarms on bounded sinks (target 0) | **0** | **0** |
| Flags on unclear sinks (review) | 6 | 0 |
| Flags on out-of-scope unbounded sinks | 0 | 0 |
| Flags on unlabeled call sites (review) | 0 | 0 |
| Repos loaded cleanly / with errors / failed | 30 / 3 / 0 | 12 / 1 / 0 |

## Study set

### In-scope unbounded findings (20)

- MISSED `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:38 `server.address (ghttp server)` (S107): incoming ghttp Request.Host; crosses the gmetric interface, caught at the ghttp call via -sinks
- MISSED `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:38 `http.route (ghttp server)` (S109): ghttp Router.Uri with raw URL.Path fallback; crosses the gmetric interface, caught at the ghttp call via -sinks
- MISSED `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:71 `server.address (ghttp server)` (S108): incoming ghttp Request.Host; crosses the gmetric interface, caught at the ghttp call via -sinks
- MISSED `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:71 `http.route (ghttp server)` (S110): ghttp Router.Uri with raw URL.Path fallback; crosses the gmetric interface, caught at the ghttp call via -sinks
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
- caught `maximhq/bifrost` plugins/telemetry/utils.go:72 `path` (A15): incoming fasthttp ctx.Path() copied verbatim (same package: map, then slice/variadic)
- MISSED `gofr-dev/gofr` pkg/gofr/http/middleware/metrics.go:155 `path` (A1): incoming r.URL.Path fallback (same function) into attribute.String in the fast path; needs -sinks for the metricsAttrer interface (attrs from arg index 3)
- MISSED `gofr-dev/gofr` pkg/gofr/http/middleware/metrics.go:161 `path` (A4): incoming r.URL.Path fallback (same function); needs -sinks for the metrics interface (labels from arg index 3)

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
- flagged `maximhq/bifrost` plugins/telemetry/main.go:968 `<customLabels>` (A10 unclear): incoming fasthttp request header values collected in collectPrometheusKeyValues (same package: map, then slice/variadic); unclear because only label names listed in the custom_labels config are emitted
- flagged `maximhq/bifrost` plugins/telemetry/main.go:969 `<customLabels>` (A14 unclear): incoming fasthttp request header values collected in collectPrometheusKeyValues (same package: map, then slice/variadic); unclear because only label names listed in the custom_labels config are emitted
- flagged `maximhq/bifrost` plugins/telemetry/utils.go:72 `<customLabels>` (A18 unclear): incoming fasthttp request header values collected in collectPrometheusKeyValues (same package: map, then slice/variadic); unclear because only label names listed in the custom_labels config are emitted

### False alarms on bounded sinks (0)

None.

### Flags on unclear sinks (6)

- `restic/rest-server` metrics.go:71: unbounded metric label: value comes from request header (r.Header.Get(s.ProxyAuthUsername)) (and 1 more source) [labels: repo]
- `restic/rest-server` metrics.go:72: unbounded metric label: value comes from request header (r.Header.Get(s.ProxyAuthUsername)) (and 1 more source) [labels: repo]
- `restic/rest-server` metrics.go:74: unbounded metric label: value comes from request header (r.Header.Get(s.ProxyAuthUsername)) (and 1 more source) [labels: repo]
- `restic/rest-server` metrics.go:75: unbounded metric label: value comes from request header (r.Header.Get(s.ProxyAuthUsername)) (and 1 more source) [labels: repo]
- `restic/rest-server` metrics.go:77: unbounded metric label: value comes from request header (r.Header.Get(s.ProxyAuthUsername)) (and 1 more source) [labels: repo]
- `restic/rest-server` metrics.go:78: unbounded metric label: value comes from request header (r.Header.Get(s.ProxyAuthUsername)) (and 1 more source) [labels: repo]

### Flags on out-of-scope unbounded sinks (0)

None.

### Flags on unlabeled call sites (0)

None.

### Repos

| Repo | Status | Caught/in-scope | Diagnostics | Seconds |
|---|---|---|---|---|
| ansrivas/fiberprometheus | ok | 0/0 | 0 | 2 |
| anywherelan/awl | ok | 0/0 | 0 | 2 |
| beego/beego | ok | 0/0 | 0 | 1 |
| cerbos/cerbos | ok | 0/0 | 0 | 3 |
| criyle/go-judge | ok | 0/0 | 0 | 3 |
| element-hq/dendrite | ok | 0/0 | 0 | 7 |
| fission/fission | ok | 0/0 | 0 | 8 |
| go-kratos/kratos | ok | 0/0 | 0 | 2 |
| gofiber/contrib | ok | 0/0 | 0 | 7 |
| gogf/gf | ok | 0/4 | 0 | 6 |
| grafana/tempo | ok | 0/0 | 0 | 32 |
| grafana/tns | ok | 0/0 | 0 | 3 |
| grpc-ecosystem/go-grpc-middleware | ok | 0/0 | 0 | 3 |
| kalbasit/ncps | errors | 0/0 | 0 | 8 |
| kubernetes/kubernetes | ok | 0/0 | 0 | 27 |
| labstack/echo-contrib | ok | 8/8 | 4 | 3 |
| matrixorigin/matrixone | errors | 0/0 | 0 | 56 |
| mulgadc/spinifex | ok | 0/0 | 0 | 35 |
| open-telemetry/opentelemetry-go-contrib | ok | 0/0 | 0 | 16 |
| owenthereal/upterm | ok | 0/0 | 0 | 7 |
| redis/go-redis | ok | 0/0 | 0 | 9 |
| restic/rest-server | ok | 0/0 | 6 | 4 |
| SaiDotFun/nibiru | ok | 0/0 | 0 | 5 |
| scionproto/scion | ok | 0/0 | 0 | 6 |
| sei-protocol/sei-chain | errors | 0/0 | 0 | 16 |
| SpecterOps/BloodHound | ok | 0/0 | 0 | 9 |
| thanos-io/thanos | ok | 0/0 | 0 | 11 |
| TheLunarCompany/lunar | ok | 0/0 | 0 | 6 |
| ytsaurus/ytsaurus | ok | 0/0 | 0 | 7 |
| zeromicro/go-zero | ok | 0/0 | 0 | 4 |
| zsais/go-gin-prometheus | ok | 3/3 | 2 | 5 |
| maximhq/bifrost (anchor) | ok | 3/3 | 3 | 13 |
| gofr-dev/gofr (anchor) | ok | 0/2 | 0 | 14 |

### Load and type errors

- `gogf/gf` warning: analyzer has no -sinks flag yet; dropped -sinks=github.com/gogf/gf/v2/os/gmetric.CounterPerformer.Inc:1,github.com/gogf/gf/v2/os/gmetric.CounterPerformer.Add:2,github.com/gogf/gf/v2/os/gmetric.UpDownCounterPerformer.Inc:1,github.com/gogf/gf/v2/os/gmetric.UpDownCounterPerformer.Dec:1,github.com/gogf/gf/v2/os/gmetric.UpDownCounterPerformer.Add:2,github.com/gogf/gf/v2/os/gmetric.HistogramPerformer.Record:1
- `kalbasit/ncps` module `.` (exit 1), 9 error line(s):
  - note (repos.json): Known load failure: pkg/database uses github.com/mattn/go-sqlite3 types that exist only in its cgo files, so with CGO_ENABLED=0 all three analyzed packages are ill-typed and skipped (29 bounded/unclear rows, no in-scope findings).
  - `pkg/database/errors.go:20:24: undefined: sqlite3.Error`
  - `pkg/database/errors.go:23:36: undefined: sqlite3.ErrBusy`
  - `pkg/database/errors.go:24:30: undefined: sqlite3.ErrLocked`
  - `pkg/database/errors.go:25:30: undefined: sqlite3.ErrProtocol`
  - `pkg/database/errors.go:58:24: undefined: sqlite3.Error`
  - `pkg/database/errors.go:60:36: undefined: sqlite3.ErrConstraint`
  - `github.com/kalbasit/ncps/pkg/cache: analysis error: failed prerequisites: cardinalintflow@github.com/kalbasit/ncps/pkg/cache`
  - `github.com/kalbasit/ncps/pkg/lock: analysis error: failed prerequisites: cardinalintflow@github.com/kalbasit/ncps/pkg/lock`
  - `github.com/kalbasit/ncps/pkg/ncps: analysis error: failed prerequisites: cardinalintflow@github.com/kalbasit/ncps/pkg/ncps`
- `matrixorigin/matrixone` module `.` (exit 1), 227 error line(s):
  - note (repos.json): Known load failure: pkg/cdc depends on matrixone cgo packages (pkg/common/malloc, bloomfilter, docfilter) whose C libraries are built by the repo Makefile; with CGO_ENABLED=0 pkg/cdc is ill-typed and skipped (no in-scope findings).
  - `pkg/common/mpool/mpool.go:1916:54: undefined: malloc.SimpleCAllocator`
  - `pkg/common/mpool/mpool.go:1921:16: undefined: malloc.NewSimpleCAllocator`
  - `pkg/common/docfilter/filter.go:264:22: undefined: bloomfilter.CBloomFilter`
  - `pkg/common/docfilter/filter.go:130:25: undefined: CbitmapFilter`
  - `pkg/common/docfilter/filter.go:131:25: undefined: CRoaringFilter`
  - `pkg/common/docfilter/filter.go:133:25: undefined: Sorted64Filter`
  - `pkg/common/docfilter/filter.go:135:16: undefined: CbitmapFilter`
  - `pkg/common/docfilter/filter.go:136:16: undefined: CRoaringFilter`
  - `pkg/common/docfilter/filter.go:138:16: undefined: Sorted64Filter`
  - `pkg/common/docfilter/key_payload.go:135:71: undefined: integerRange`
  - … 217 more in scorecard.json
- `sei-protocol/sei-chain` module `.` (exit 1), 4 error line(s):
  - note (repos.json): Known partial load failure: app and evmrpc depend on CosmWasm wasmvm, which is cgo-only (wasmvm.NewVM), so with CGO_ENABLED=0 those two packages are skipped; the other seven load (no in-scope findings).
  - `sei-wasmd/x/wasm/keeper/keeper.go:109:24: undefined: wasmvm.NewVM`
  - `sei-wasmd/x/wasm/keeper/keeper.go:113:27: undefined: wasmvm.NewVM`
  - `github.com/sei-protocol/sei-chain/app: analysis error: failed prerequisites: cardinalintflow@github.com/sei-protocol/sei-chain/app`
  - `github.com/sei-protocol/sei-chain/evmrpc: analysis error: failed prerequisites: cardinalintflow@github.com/sei-protocol/sei-chain/evmrpc`
- `gofr-dev/gofr` warning: analyzer has no -sinks flag yet; dropped -sinks=gofr.dev/pkg/gofr/http/middleware.metrics.RecordHistogram:3,gofr.dev/pkg/gofr/http/middleware.metricsAttrer.RecordHistogramAttrs:3

## Held-out set

### In-scope unbounded findings (2)

- caught `grafana/dskit` middleware/grpc_cluster.go:135 `request_cluster_validation_label` (HS2): gRPC incoming metadata read in package clusterutil (GetClusterFromIncomingContext) and returned to middleware (cross-package concrete call); recorded only when not in the allowed list
- caught `grafana/dskit` middleware/http_cluster.go:189 `request_cluster_validation_label` (HS21): net/http request header read in package clusterutil (GetClusterFromRequest) and returned to middleware (cross-package concrete call); recorded only when not in the allowed list

### Other in-scope rows (bounded must stay quiet; unclear for review) (0)

None.

### False alarms on bounded sinks (0)

None.

### Flags on unclear sinks (0)

None.

### Flags on out-of-scope unbounded sinks (0)

None.

### Flags on unlabeled call sites (0)

None.

### Repos

| Repo | Status | Caught/in-scope | Diagnostics | Seconds |
|---|---|---|---|---|
| anyproto/any-sync | ok | 0/0 | 0 | 5 |
| apache/dubbo-go | ok | 0/0 | 0 | 5 |
| civitai/civitai | ok | 0/0 | 0 | 5 |
| encoredev/encore | ok | 0/0 | 0 | 4 |
| flanksource/canary-checker | ok | 0/0 | 0 | 333 |
| golang/exp | ok | 0/0 | 0 | 1 |
| goravel/framework | ok | 0/0 | 0 | 4 |
| grafana/dskit | ok | 2/2 | 2 | 4 |
| kubernetes-sigs/controller-runtime | ok | 0/0 | 0 | 6 |
| micro/go-micro | ok | 0/0 | 0 | 3 |
| milvus-io/milvus | errors | 0/0 | 0 | 310 |
| storj/storj | ok | 0/0 | 0 | 2 |
| strukturag/nextcloud-spreed-signaling | ok | 0/0 | 0 | 6 |

### Load and type errors

- `milvus-io/milvus` module `.` (exit 1), 1322 error line(s):
  - note (repos.json): Held-out. Known partial load failure: internal/storagev2/packed is cgo-only (milvus-storage C++ FFI), so with CGO_ENABLED=0 cmd/milvus, internal/coordinator and internal/datacoord/bulkimport are ill-typed and skipped (21 bounded rows); internal/cdc/replication/replicatestream loads (no in-scope rows).
  - `internal/storagev2/packed/milvus_table.go:50:11: undefined: FileInfo`
  - `internal/storagev2/packed/stats_resolver.go:51:28: undefined: ManifestStat`
  - `internal/storagev2/packed/utils.go:41:35: undefined: Fragment`
  - `internal/storagev2/packed/manifest_delta_proto.go:18:42: undefined: ColumnGroupEntry`
  - `internal/storagev2/packed/manifest_delta_proto.go:44:74: undefined: ColumnGroupEntry`
  - `internal/storagev2/packed/manifest_delta_proto.go:69:35: undefined: StatEntry`
  - `internal/storagev2/packed/manifest_delta_proto.go:85:66: undefined: StatEntry`
  - `internal/storagev2/packed/milvus_table.go:113:6: undefined: FileInfo`
  - `internal/storagev2/packed/milvus_table.go:237:8: undefined: ExternalSpecContext`
  - `internal/storagev2/packed/milvus_table.go:267:60: undefined: ExternalSpecContext`
  - … 1312 more in scorecard.json
