# Test cases

Case packages live in `testdata/src`; stubs for external APIs live under their import paths there (`github.com/...`, `go.opentelemetry.io/...`, `gofr.dev/...`).

Contract for every case:

- A finding is reported on the line of the sink call (`WithLabelValues`, `With`, `GetMetricWith*`, `(Must)CurryWith`, the instrument `Add`/`Record` that receives `metric.WithAttributes`/`WithAttributeSet`, or a `-sinks` wrapper call). Its message starts with `unbounded metric label`.
- One diagnostic per sink call, however many labels or callers make it unbounded. A sink inside a helper is reported once, inside the helper.
- `//cardinalint:ignore` without a reason does not suppress, and is reported at the directive with a message starting `cardinalint:ignore needs a reason`.

Each line is one function: **flag** = it holds sink calls that must be reported, **quiet** = sink calls that must not be. Numbers are sink calls. Totals: 149 functions, 115 flagged sink calls, 97 quiet sink calls.

## nethttp: net/http sources (raw: URL.Path, URL.String(), Host, URL.RawPath, RequestURI; bounded: Pattern, Method)

- `nethttp/nethttp.go` `path`: flag 1
- `nethttp/nethttp.go` `urlString`: flag 1
- `nethttp/nethttp.go` `host`: flag 1
- `nethttp/nethttp.go` `rawPath`: flag 1
- `nethttp/nethttp.go` `requestURI`: flag 1
- `nethttp/nethttp.go` `pattern`: quiet 1
- `nethttp/nethttp.go` `method`: quiet 1
- `nethttp/nethttp.go` `constant`: quiet 1
- `nethttp/nethttp.go` `handler.ServeHTTP`: flag 1
- `nethttp/nethttp.go` `patternHandler.ServeHTTP`: quiet 1
- `nethttp/nethttp.go` `middleware`: flag 1
- `nethttp/nethttp.go` `patternMiddleware`: quiet 1
- `nethttp/nethttp.go` `register`: flag 1, quiet 1
- `nethttp/nethttp.go` `derived`: flag 1

## gorilla: gorilla/mux (template: CurrentRoute(r).GetPathTemplate())

- `gorilla/gorilla.go` `templateMiddleware`: quiet 1
- `gorilla/gorilla.go` `rawMiddleware`: flag 1

## chi: chi v5 (template: RouteContext(ctx).RoutePattern())

- `chi/chi.go` `templateMiddleware`: quiet 1
- `chi/chi.go` `rawMiddleware`: flag 1
- `chi/chi.go` `rawHost`: flag 1

## gin: gin (raw: c.Request.URL.Path/Host; template: c.FullPath())

- `gin/gin.go` `rawPath`: flag 1
- `gin/gin.go` `rawHost`: flag 1
- `gin/gin.go` `fullPath`: quiet 1
- `gin/gin.go` `methodAndHandler`: quiet 2
- `gin/gin.go` `middleware`: flag 1

## echo: echo v4 (raw: c.Request().URL.Path/Host/URL.String(); template: c.Path())

- `echo/echo.go` `rawPath`: flag 1
- `echo/echo.go` `rawHost`: flag 1
- `echo/echo.go` `template`: quiet 1
- `echo/echo.go` `middleware`: flag 1, quiet 1

## fasthttp: fasthttp (raw: Path(), Host(), RequestURI(), URI().Path())

- `fasthttp/fasthttp.go` `path`: flag 1
- `fasthttp/fasthttp.go` `host`: flag 1
- `fasthttp/fasthttp.go` `requestURI`: flag 1
- `fasthttp/fasthttp.go` `uriPath`: flag 1
- `fasthttp/fasthttp.go` `method`: quiet 1
- `fasthttp/fasthttp.go` `middleware`: flag 1, quiet 1

## fiber: fiber v2 (raw: Path(), OriginalURL(), Hostname(); template: Route().Path)

- `fiber/fiber.go` `path`: flag 1
- `fiber/fiber.go` `originalURL`: flag 1
- `fiber/fiber.go` `hostname`: flag 1
- `fiber/fiber.go` `route`: quiet 1
- `fiber/fiber.go` `method`: quiet 1

## gf: gf v2 ghttp (raw: embedded r.URL.Path/r.Host; template: r.Router.Uri, GetServeHandler().Handler.Router.Uri)

- `gf/gf.go` `path`: flag 1
- `gf/gf.go` `host`: flag 1
- `gf/gf.go` `routerURI`: quiet 1
- `gf/gf.go` `serveHandlerURI`: quiet 1

## prometheusapis: every client_golang sink method on Counter/Gauge/Histogram/SummaryVec, Labels literal and variable

- `prometheusapis/prometheusapis.go` `withLabelValues`: flag 4, quiet 4
- `prometheusapis/prometheusapis.go` `with`: flag 4, quiet 2
- `prometheusapis/prometheusapis.go` `getMetric`: flag 4, quiet 2
- `prometheusapis/prometheusapis.go` `curry`: flag 4, quiet 6
- `prometheusapis/prometheusapis.go` `labelsVariable`: flag 2, quiet 1

## otel: OTel metric.WithAttributes / WithAttributeSet passed to Add/Record

- `otel/otel.go` `withAttributes`: flag 5, quiet 3
- `otel/otel.go` `withAttributeSet`: flag 2, quiet 1
- `otel/otel.go` `attributeSlice`: flag 1, quiet 1
- `otel/otel.go` `record`: flag 1

## spans: OTel span attributes are not sinks

- `spans/spans.go` `setAttributes`: quiet 1
- `spans/spans.go` `startOptions`: quiet 1
- `spans/spans.go` `event`: quiet 1
- `spans/spans.go` `shared`: flag 1, quiet 1

## tracking_locals: locals and string transforms; non-string values do not carry

- `tracking_locals/locals.go` `assignChain`: flag 1
- `tracking_locals/locals.go` `concat`: flag 1
- `tracking_locals/locals.go` `sprintf`: flag 1
- `tracking_locals/locals.go` `stringsFuncs`: flag 1
- `tracking_locals/locals.go` `cut`: flag 1
- `tracking_locals/locals.go` `bytesRoundTrip`: flag 1
- `tracking_locals/locals.go` `overwritten`: quiet 1
- `tracking_locals/locals.go` `boolDerived`: quiet 1
- `tracking_locals/locals.go` `unrelatedLocal`: quiet 1

## tracking_calls: in-package calls: args, returns, multi-results, helper sinks

- `tracking_calls/calls.go` `viaReturn`: flag 1
- `tracking_calls/calls.go` `viaMultiReturn`: flag 1, quiet 1
- `tracking_calls/calls.go` `observe`: flag 1
- `tracking_calls/calls.go` `recorder.record`: flag 1
- `tracking_calls/calls.go` `observeMethod`: quiet 1
- `tracking_calls/calls.go` `recordRequest`: flag 1

## tracking_maps: maps: literals, writes, map to ordered slice, range

- `tracking_maps/maps.go` `literalLookup`: flag 1
- `tracking_maps/maps.go` `elementWrite`: flag 1
- `tracking_maps/maps.go` `mapToSlice`: flag 1
- `tracking_maps/maps.go` `rangeOverMap`: flag 1
- `tracking_maps/maps.go` `constantMap`: quiet 1
- `tracking_maps/maps.go` `constantLabels`: quiet 1

## tracking_slices: slices: literal, indexed write, append, copy, variadic

- `tracking_slices/slices.go` `literal`: flag 1
- `tracking_slices/slices.go` `indexedWrite`: flag 1
- `tracking_slices/slices.go` `appended`: flag 1
- `tracking_slices/slices.go` `copied`: flag 1
- `tracking_slices/slices.go` `element`: flag 1
- `tracking_slices/slices.go` `observe`: flag 1
- `tracking_slices/slices.go` `observeBounded`: quiet 1
- `tracking_slices/slices.go` `constantSlices`: quiet 1

## tracking_fields: struct fields: same function, via helper, across methods

- `tracking_fields/fields.go` `sameFunction`: flag 1, quiet 1
- `tracking_fields/fields.go` `recordInfo`: flag 1
- `tracking_fields/fields.go` `tracker.flush`: flag 1, quiet 1
- `tracking_fields/fields.go` `server.ServeHTTP`: quiet 1

## tracking_closures: closures, defer, func values, func-typed field default, method value

- `tracking_closures/closures.go` `captured`: flag 1
- `tracking_closures/closures.go` `deferred`: flag 1
- `tracking_closures/closures.go` `deferredArgs`: flag 1
- `tracking_closures/closures.go` `funcValue`: flag 1
- `tracking_closures/closures.go` `funcValueBounded`: quiet 1
- `tracking_closures/closures.go` `Middleware.Wrap`: flag 1, quiet 1
- `tracking_closures/closures.go` `methodValue`: flag 1

## branches: branch merges and template-with-raw-fallback

- `branches/branches.go` `emptyFallback`: flag 1
- `branches/branches.go` `templateOrRaw`: flag 1
- `branches/branches.go` `configFlag`: flag 1
- `branches/branches.go` `switchDefault`: flag 1
- `branches/branches.go` `viaHelper`: flag 1
- `branches/branches.go` `allBounded`: quiet 1
- `branches/branches.go` `templateOrConstant`: quiet 1
- `branches/branches.go` `rawOnlyLogged`: quiet 1

## guards: guards: switch/== constants, read-only allowlist map literal, constant-only normalizer

- `guards/guards.go` `switchConstants`: quiet 1
- `guards/guards.go` `switchDefaultRaw`: flag 1
- `guards/guards.go` `equalConstants`: quiet 2
- `guards/guards.go` `notEqualReplaces`: quiet 1
- `guards/guards.go` `notEqualExcludesOne`: flag 1
- `guards/guards.go` `sinkOutsideGuard`: flag 1
- `guards/guards.go` `allowlist`: quiet 1
- `guards/guards.go` `allowlistEarlyReturn`: quiet 1
- `guards/guards.go` `allowlistBool`: quiet 1
- `guards/guards.go` `writtenMap`: flag 1
- `guards/guards.go` `normalizer`: quiet 1
- `guards/guards.go` `leakyNormalizer`: flag 1

## outgoing: client requests (NewRequest, RoundTrip, resp.Request) are not sources

- `outgoing/outgoing.go` `newRequest`: quiet 2
- `outgoing/outgoing.go` `plainNewRequest`: quiet 1
- `outgoing/outgoing.go` `instrumentedTransport.RoundTrip`: quiet 1
- `outgoing/outgoing.go` `instrument`: quiet 1
- `outgoing/outgoing.go` `get`: quiet 1

## unknown_origin: values of unknown origin are not reported

- `unknown_origin/unknown.go` `Record`: quiet 1
- `unknown_origin/unknown.go` `record`: quiet 1
- `unknown_origin/unknown.go` `FromInterface`: quiet 1
- `unknown_origin/unknown.go` `FromEnv`: quiet 1
- `unknown_origin/unknown.go` `FromCallback`: quiet 1
- `unknown_origin/unknown.go` `FromSlice`: quiet 1

## wrappers: -sinks declared wrappers (run in TestSinksFlag)

- `wrappers/wrappers.go` `gofrHandler`: flag 2, quiet 3
- `wrappers/wrappers.go` `server.ServeHTTP`: flag 1, quiet 1
- `wrappers/wrappers.go` `emitHandler`: flag 1, quiet 1

## wrappers_noconfig: same wrapper calls without -sinks

- `wrappers_noconfig/wrappers.go` `gofrHandler`: quiet 2
- `wrappers_noconfig/wrappers.go` `server.ServeHTTP`: quiet 1
- `wrappers_noconfig/wrappers.go` `emitHandler`: quiet 1

## suppression: //cardinalint:ignore <reason>

`noReasonAbove` and `noReasonSameLine` also expect one `cardinalint:ignore needs a reason` diagnostic each (117 expected diagnostics in all).

- `suppression/suppression.go` `lineAbove`: quiet 1
- `suppression/suppression.go` `sameLine`: quiet 1
- `suppression/suppression.go` `noReasonAbove`: flag 1
- `suppression/suppression.go` `noReasonSameLine`: flag 1
- `suppression/suppression.go` `tooFarAbove`: flag 1
- `suppression/suppression.go` `onlyOneSink`: flag 1, quiet 1

## realbugs/bifrost: real bug: fasthttp path -> map -> slice -> WithLabelValues

- `realbugs/bifrost/bifrost.go` `safeObserve`: flag 1 ([evidence](https://github.com/maximhq/bifrost/blob/5de1545c70a1fd2aa0a96873fdfa0022508d249f/plugins/telemetry/utils.go#L35))
- `realbugs/bifrost/bifrost.go` `Plugin.HTTPMiddleware`: flag 2 ([evidence](https://github.com/maximhq/bifrost/blob/5de1545c70a1fd2aa0a96873fdfa0022508d249f/plugins/telemetry/utils.go#L35))

## realbugs/echocontrib: real bug: c.Path() with raw 404 fallback; raw Host

- `realbugs/echocontrib/echocontrib.go` `NewMiddlewareWithConfig`: flag 2 ([evidence](https://github.com/labstack/echo-contrib/blob/1c1e57f14f9d4117b1cb3755c5b62067f8f0e312/echoprometheus/prometheus.go#L274))

## realbugs/ginprometheus: real bug: default func field returns raw path; raw Host

- `realbugs/ginprometheus/ginprometheus.go` `Prometheus.HandlerFunc`: flag 2 ([evidence](https://github.com/zsais/go-gin-prometheus/blob/17e00be7341dc217e6e326661c0b193389ce1fff/middleware.go#L202))

## realbugs/gf: real bug: raw Host; router URI with raw fallback; map[string]any -> attrs

- `realbugs/gf/gf.go` `metricManager.HandleRequest`: flag 2, quiet 1 ([evidence](https://github.com/gogf/gf/blob/894904776f06cb0933de68333a9733ae30958ae5/net/ghttp/ghttp_server_metric.go#L173))

## realbugs/gofr: real bug: mux template with raw fallback -> wrapper interface (-sinks)

- `realbugs/gofr/gofr.go` `Metrics`: flag 1 ([evidence](https://github.com/gofr-dev/gofr/blob/8af7695df3c7109dd1b817fce745e7ae6d7b9dfb/pkg/gofr/http/middleware/metrics.go#L29-L53))

## realbugs/lunar: real bug: proxied URL via struct + interface -> recorder interface (-sinks)

- `realbugs/lunar/lunar.go` `proxy.ServeHTTP`: flag 1 ([evidence](https://github.com/TheLunarCompany/lunar/blob/d93aa16f0e1bc810cbf1c62b880bed2510b38787/proxy/src/services/lunar-engine/streams/types/request.util.go#L200))

## fpguards/sei: guarded FP: allowlist-map RPC method buckets

- `fpguards/sei/sei.go` `limiter.ServeHTTP`: quiet 1 ([evidence](https://github.com/sei-protocol/sei-chain/blob/7f73ff2578ecb2268d7b0bc0e57aa86ad76b6d50/ratelimiter/method_bucket.go#L81))

## fpguards/scion: guarded FP: switch normalizer returning constants

- `fpguards/scion/scion.go` `registrationServer.ServeHTTP`: quiet 1 ([evidence](https://github.com/scionproto/scion/blob/79114546b840eb451120d33d4a53ffd786227ff3/control/segreg/grpc/registration_server.go#L200))

## fpguards/bloodhound: guarded FP: route template or constant

- `fpguards/bloodhound/bloodhound.go` `MetricsMiddleware`: quiet 2 ([evidence](https://github.com/SpecterOps/BloodHound/blob/9045c573f770909ad32e17b3aff114484d09e327/cmd/api/src/api/middleware/middleware.go#L363))
