# cardinalint corpus scorecard

Generated 2026-11-25T14:46:48Z from cardinalint `f321d68` by `go run ./corpus/score`.

| | |
|---|---|
| In-scope unbounded findings caught | **0 / 20** |
| False alarms on bounded sinks (target 0) | **0** |
| Flags on unclear sinks (review) | 0 |
| Flags on out-of-scope unbounded sinks | 0 |
| Flags on unlabeled call sites (review) | 0 |
| Repos loaded cleanly / with errors / failed | 30 / 3 / 0 |

## In-scope unbounded findings

- MISSED `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:38 `server.address (ghttp server)` (S107): incoming ghttp Request.Host; crosses the gmetric interface, caught at the ghttp call via -sinks
- MISSED `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:38 `http.route (ghttp server)` (S109): ghttp Router.Uri with raw URL.Path fallback; crosses the gmetric interface, caught at the ghttp call via -sinks
- MISSED `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:71 `server.address (ghttp server)` (S108): incoming ghttp Request.Host; crosses the gmetric interface, caught at the ghttp call via -sinks
- MISSED `gogf/gf` contrib/metric/otelmetric/otelmetric_util.go:71 `http.route (ghttp server)` (S110): ghttp Router.Uri with raw URL.Path fallback; crosses the gmetric interface, caught at the ghttp call via -sinks
- MISSED `labstack/echo-contrib` echoprometheus/prometheus.go:287 `host` (S19): incoming c.Request().Host (same function)
- MISSED `labstack/echo-contrib` echoprometheus/prometheus.go:287 `url` (S23): echo c.Path() with raw URL.Path fallback for unmatched routes (same function)
- MISSED `labstack/echo-contrib` echoprometheus/prometheus.go:292 `host` (S20): incoming c.Request().Host (same function)
- MISSED `labstack/echo-contrib` echoprometheus/prometheus.go:292 `url` (S24): echo c.Path() with raw URL.Path fallback for unmatched routes (same function)
- MISSED `labstack/echo-contrib` echoprometheus/prometheus.go:297 `host` (S21): incoming c.Request().Host (same function)
- MISSED `labstack/echo-contrib` echoprometheus/prometheus.go:297 `url` (S25): echo c.Path() with raw URL.Path fallback for unmatched routes (same function)
- MISSED `labstack/echo-contrib` echoprometheus/prometheus.go:302 `host` (S22): incoming c.Request().Host (same function)
- MISSED `labstack/echo-contrib` echoprometheus/prometheus.go:302 `url` (S26): echo c.Path() with raw URL.Path fallback for unmatched routes (same function)
- MISSED `zsais/go-gin-prometheus` middleware.go:491 `url` (S3): incoming gin c.Request.URL.Path via the default ReqCntURLLabelMappingFn closure (same package)
- MISSED `zsais/go-gin-prometheus` middleware.go:503 `host` (S8): incoming c.Request.Host copied verbatim (same function)
- MISSED `zsais/go-gin-prometheus` middleware.go:503 `url` (S9): incoming gin c.Request.URL.Path via the default ReqCntURLLabelMappingFn closure (same package)
- MISSED `maximhq/bifrost` plugins/telemetry/main.go:968 `path` (A7): incoming fasthttp ctx.Path() copied verbatim (same package: map, then slice/variadic)
- MISSED `maximhq/bifrost` plugins/telemetry/main.go:969 `path` (A11): incoming fasthttp ctx.Path() copied verbatim (same package: map, then slice/variadic)
- MISSED `maximhq/bifrost` plugins/telemetry/utils.go:72 `path` (A15): incoming fasthttp ctx.Path() copied verbatim (same package: map, then slice/variadic)
- MISSED `gofr-dev/gofr` pkg/gofr/http/middleware/metrics.go:155 `path` (A1): incoming r.URL.Path fallback (same function) into attribute.String in the fast path; needs -sinks for the metricsAttrer interface (attrs from arg index 3)
- MISSED `gofr-dev/gofr` pkg/gofr/http/middleware/metrics.go:161 `path` (A4): incoming r.URL.Path fallback (same function); needs -sinks for the metrics interface (labels from arg index 3)

## False alarms on bounded sinks (0)

None.

## Flags on unclear sinks (0)

None.

## Flags on out-of-scope unbounded sinks (0)

None.

## Flags on unlabeled call sites (0)

None.

## Repos

| Repo | Status | Caught/in-scope | Diagnostics | Seconds |
|---|---|---|---|---|
| ansrivas/fiberprometheus | ok | 0/0 | 0 | 1 |
| anywherelan/awl | ok | 0/0 | 0 | 2 |
| beego/beego | ok | 0/0 | 0 | 1 |
| cerbos/cerbos | ok | 0/0 | 0 | 2 |
| criyle/go-judge | ok | 0/0 | 0 | 2 |
| element-hq/dendrite | ok | 0/0 | 0 | 4 |
| fission/fission | ok | 0/0 | 0 | 3 |
| go-kratos/kratos | ok | 0/0 | 0 | 1 |
| gofiber/contrib | ok | 0/0 | 0 | 3 |
| gogf/gf | ok | 0/4 | 0 | 3 |
| grafana/tempo | ok | 0/0 | 0 | 8 |
| grafana/tns | ok | 0/0 | 0 | 1 |
| grpc-ecosystem/go-grpc-middleware | ok | 0/0 | 0 | 1 |
| kalbasit/ncps | errors | 0/0 | 0 | 3 |
| kubernetes/kubernetes | ok | 0/0 | 0 | 4 |
| labstack/echo-contrib | ok | 0/8 | 0 | 1 |
| matrixorigin/matrixone | errors | 0/0 | 0 | 9 |
| mulgadc/spinifex | ok | 0/0 | 0 | 5 |
| open-telemetry/opentelemetry-go-contrib | ok | 0/0 | 0 | 4 |
| owenthereal/upterm | ok | 0/0 | 0 | 1 |
| redis/go-redis | ok | 0/0 | 0 | 2 |
| restic/rest-server | ok | 0/0 | 0 | 1 |
| SaiDotFun/nibiru | ok | 0/0 | 0 | 1 |
| scionproto/scion | ok | 0/0 | 0 | 1 |
| sei-protocol/sei-chain | errors | 0/0 | 0 | 4 |
| SpecterOps/BloodHound | ok | 0/0 | 0 | 2 |
| thanos-io/thanos | ok | 0/0 | 0 | 4 |
| TheLunarCompany/lunar | ok | 0/0 | 0 | 2 |
| ytsaurus/ytsaurus | ok | 0/0 | 0 | 3 |
| zeromicro/go-zero | ok | 0/0 | 0 | 2 |
| zsais/go-gin-prometheus | ok | 0/3 | 0 | 2 |
| maximhq/bifrost (anchor) | ok | 0/3 | 0 | 2 |
| gofr-dev/gofr (anchor) | ok | 0/2 | 0 | 2 |

## Load and type errors

- `gogf/gf` warning: analyzer has no -sinks flag yet; dropped -sinks=github.com/gogf/gf/v2/os/gmetric.CounterPerformer.Inc:1,github.com/gogf/gf/v2/os/gmetric.CounterPerformer.Add:2,github.com/gogf/gf/v2/os/gmetric.UpDownCounterPerformer.Inc:1,github.com/gogf/gf/v2/os/gmetric.UpDownCounterPerformer.Dec:1,github.com/gogf/gf/v2/os/gmetric.UpDownCounterPerformer.Add:2,github.com/gogf/gf/v2/os/gmetric.HistogramPerformer.Record:1
- `kalbasit/ncps` module `.` (exit 1), 9 error line(s):
  - note (repos.json): Known load failure: pkg/database uses github.com/mattn/go-sqlite3 types that exist only in its cgo files, so with CGO_ENABLED=0 all three analyzed packages are ill-typed and skipped (29 bounded/unclear rows, no in-scope findings).
  - `pkg/database/errors.go:20:24: undefined: sqlite3.Error`
  - `pkg/database/errors.go:23:36: undefined: sqlite3.ErrBusy`
  - `pkg/database/errors.go:24:30: undefined: sqlite3.ErrLocked`
  - `pkg/database/errors.go:25:30: undefined: sqlite3.ErrProtocol`
  - `pkg/database/errors.go:58:24: undefined: sqlite3.Error`
  - `pkg/database/errors.go:60:36: undefined: sqlite3.ErrConstraint`
  - `github.com/kalbasit/ncps/pkg/cache: analysis error: failed prerequisites: buildssa@github.com/kalbasit/ncps/pkg/cache`
  - `github.com/kalbasit/ncps/pkg/lock: analysis error: failed prerequisites: buildssa@github.com/kalbasit/ncps/pkg/lock`
  - `github.com/kalbasit/ncps/pkg/ncps: analysis error: failed prerequisites: buildssa@github.com/kalbasit/ncps/pkg/ncps`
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
  - `github.com/sei-protocol/sei-chain/app: analysis error: failed prerequisites: buildssa@github.com/sei-protocol/sei-chain/app`
  - `github.com/sei-protocol/sei-chain/evmrpc: analysis error: failed prerequisites: buildssa@github.com/sei-protocol/sei-chain/evmrpc`
- `gofr-dev/gofr` warning: analyzer has no -sinks flag yet; dropped -sinks=gofr.dev/pkg/gofr/http/middleware.metrics.RecordHistogram:3,gofr.dev/pkg/gofr/http/middleware.metricsAttrer.RecordHistogramAttrs:3
