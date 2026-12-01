# Test cases

Case packages live in `testdata/src`; stubs for external APIs live under their import paths there (`github.com/...`, `go.opentelemetry.io/...`, `google.golang.org/...`, `gofr.dev/...`). `testdata/witness` holds runtime checks of framework behavior the cases rely on, each in its own module.

Contract for every case:

- A finding is reported on the line of the sink call (`WithLabelValues`, `With`, `GetMetricWith*`, `(Must)CurryWith`, the instrument `Add`/`Record` that receives `metric.WithAttributes`/`WithAttributeSet`, or a `-sinks` wrapper call). Its message is `unbounded metric label: value comes from` and every distinct value, each as its description and expression; the `// want` pattern spells out the whole set and ends in `$` (`TestWantsNameValues`).
- One diagnostic per sink call, however many labels or callers make it unbounded. The same expression read in several places is named once; values are in the order of their sources. A sink inside a helper of the same package is reported once, inside the helper.
- Across packages, a concrete (non-interface) function or method of another package (of the module or a dependency) is followed through go/analysis facts. If it returns a source value, its result is a source. If a parameter reaches a sink in it, calls to it are sink calls: the finding is reported at the call into the helper, in the calling package (once per call, as for a `-sinks` wrapper), never at the helper's own sink, which its package reports only when something in that package makes it unbounded. A call into such a helper made inside a same-package helper is that helper's sink call, reported once there. Calls through interfaces are not followed on the source side and are sinks only with `-sinks`. Framework APIs listed below as sources or bounded are modeled, not followed into.
- `//cardinalint:ignore` without a reason does not suppress, and is reported at the directive with a message starting `cardinalint:ignore needs a reason`.

Sources are values of incoming (server-side) requests that the client controls:

- the raw path, URL and Host (per framework below);
- path parameter values (`pathparams`);
- every request header, including User-Agent and Referer, and gRPC incoming metadata (`headers`, `grpcmetadata`);
- the client address and IP accessors (`clientip`).

Bounded: route templates, the HTTP method, path parameter names, response headers, and bools or lengths derived from a source. Not sources: anything of an outgoing (client) request or its response, fasthttp `ctx.UserValue`, gin `c.Get` (context store). Out of scope for v1 (no cases): query parameters, request bodies, domain IDs, `err.Error()`, RPC method names.

A func stored in a struct field and called later is tracked: its possible values are all funcs assigned to that field in the package (composite literals, assignments, package-level vars, functional options). Funcs assigned only outside the package are unknown and not reported.

`TestIgnoreDirective`, `TestTestFileForms`, `TestWrapperPositions` and `sinks_test.go` hold further cases that a case file can't. Each line is one function: **flag** = it holds sink calls that must be reported, **quiet** = sink calls that must not be. Numbers are sink calls (including calls into a cross-package sink helper). Totals: 495 functions, 483 flagged sink calls, 297 quiet sink calls.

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
- `nethttp/more.go` `urlMethods`: flag 4
- `nethttp/more.go` `aliases`: flag 1
- `nethttp/more.go` `pointerAliases`: flag 1

## gorilla: gorilla/mux (template: CurrentRoute(r).GetPathTemplate())

- `gorilla/gorilla.go` `templateMiddleware`: quiet 1
- `gorilla/gorilla.go` `rawMiddleware`: flag 1

## chi: chi v5 (template: RouteContext(ctx).RoutePattern())

- `chi/chi.go` `templateMiddleware`: quiet 1
- `chi/chi.go` `rawMiddleware`: flag 1
- `chi/chi.go` `rawHost`: flag 1
- `chi/context.go` `routeContext`: flag 4, quiet 3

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
- `fasthttp/more.go` `uri`: flag 6
- `fasthttp/more.go` `request`: flag 3
- `fasthttp/more.go` `header`: flag 7, quiet 1
- `fasthttp/more.go` `client`: quiet 3
- `fasthttp/more.go` `transport.RoundTrip`: quiet 2

## fiber: fiber v2 (raw: Path(), OriginalURL(), Hostname(); Route().Path bounded except in the ErrorHandler)

`Route().Path` is bounded everywhere (route handlers, middleware before or after `c.Next()`) except in a function registered as the app's ErrorHandler through `fiber.Config{ErrorHandler: ...}` in the same package, as a func literal or a named func. There it is unbounded: for a request that matched no route it is the raw path when no middleware ran, and the last middleware's mount path (`"/"`) otherwise. The ErrorHandler's err is then a fresh `*fiber.Error` with Code 404, or the `fiber.ErrMethodNotAllowed` sentinel (405) when the path is registered only under other methods. It is also the raw path when the server rejects a request before routing it, with Code 400, 408, 413, 431, 501 or 502. `testdata/witness/fiberroute` shows all of this at runtime (`cd testdata/witness/fiberroute && go test -v`).

In the ErrorHandler the value is bounded only where a branch replaced it with a constant for each of those codes, for example with the range check `fe.Code >= 400`, with `fe` from `errors.As(err, &fe)` or a type assertion `err.(*fiber.Error)`. `errors.Is(err, fiber.ErrNotFound)` is not a guard: the router never returns that sentinel, so the branch never runs. Branches that miss one of the codes are flagged. `fiber/contrib.go` uses a minimal fiber v3 stub, because `c.Matched()` exists only in v3.

- `fiber/fiber.go` `path`: flag 1
- `fiber/fiber.go` `originalURL`: flag 1
- `fiber/fiber.go` `hostname`: flag 1
- `fiber/fiber.go` `route`: quiet 1
- `fiber/fiber.go` `method`: quiet 1
- `fiber/errorhandler.go` `errorHandlerLiteral`: flag 1
- `fiber/errorhandler.go` `errorHandlerNamed`: flag 1
- `fiber/errorhandler.go` `errorHandlerIs`: flag 1
- `fiber/errorhandler.go` `errorHandlerNotFoundOnly`: flag 1
- `fiber/errorhandler.go` `errorHandlerMethodNotAllowedOnly`: flag 1
- `fiber/errorhandler.go` `errorHandlerOtherCode`: flag 1
- `fiber/errorhandler.go` `errorHandlerAsBoth`: flag 1
- `fiber/errorhandler.go` `errorHandlerAssertBoth`: flag 1
- `fiber/errorhandler.go` `errorHandlerRange`: quiet 1
- `fiber/errorhandler.go` `middlewareAfterNext`: quiet 1
- `fiber/errorhandler.go` `routeHandler`: quiet 1
- `fiber/errorcodes.go` `errorHandlerNotNotFound`: flag 1
- `fiber/errorcodes.go` `errorHandlerAbove404`: flag 1
- `fiber/errorcodes.go` `errorHandlerClientErrors`: flag 1
- `fiber/errorcodes.go` `errorHandlerNoTooLarge`: flag 1
- `fiber/errorcodes.go` `errorHandlerEachCode`: quiet 1
- `fiber/errorcodes.go` `errorHandlerOtherErrors`: quiet 1
- `fiber/contrib.go` `contribMiddleware`: quiet 1
- `fiber/more.go` `more`: flag 5, quiet 2
- `fiber/registered.go` `errorHandlers.handle`: flag 1
- `fiber/registered.go` `errorHandlers.other`: quiet 1
- `fiber/registered.go` `withClosure`: flag 1
- `fiber/registered.go` `assigned`: flag 1
- `fiber/v3.go` `v3`: flag 19, quiet 5

## gf: gf v2 ghttp (raw: embedded r.URL.Path/r.Host; template: r.Router.Uri, GetServeHandler().Handler.Router.Uri)

- `gf/gf.go` `path`: flag 1
- `gf/gf.go` `host`: flag 1
- `gf/gf.go` `routerURI`: quiet 1
- `gf/gf.go` `serveHandlerURI`: quiet 1
- `gf/more.go` `accessors`: flag 3, quiet 3

## pathparams: path parameter values (net/http PathValue, gorilla mux.Vars, chi URLParam, gin Param/Params, echo Param/ParamValues, fiber Params/AllParams, gf GetRouter/GetRouterMap); names and fasthttp UserValue are not sources

- `pathparams/nethttp.go` `pathValue`: flag 1
- `pathparams/nethttp.go` `pathValueMiddleware`: flag 1, quiet 1
- `pathparams/nethttp.go` `pathValuePresent`: quiet 1
- `pathparams/gorilla.go` `gorillaVars`: flag 1
- `pathparams/gorilla.go` `gorillaVarsRange`: flag 1
- `pathparams/gorilla.go` `gorillaVarNames`: quiet 1
- `pathparams/chi.go` `chiURLParam`: flag 1
- `pathparams/chi.go` `chiURLParamPresent`: quiet 1
- `pathparams/gin.go` `ginParam`: flag 1
- `pathparams/gin.go` `ginParamsByName`: flag 1
- `pathparams/gin.go` `ginParamsRange`: flag 1, quiet 1
- `pathparams/gin.go` `ginParamKeys`: quiet 1
- `pathparams/echo.go` `echoParam`: flag 1
- `pathparams/echo.go` `echoParamValues`: flag 1
- `pathparams/echo.go` `echoParamNames`: quiet 1
- `pathparams/fasthttp.go` `fasthttpUserValue`: quiet 1
- `pathparams/fiber.go` `fiberParams`: flag 1
- `pathparams/fiber.go` `fiberAllParams`: flag 1
- `pathparams/fiber.go` `fiberParamNames`: quiet 1
- `pathparams/gf.go` `gfGetRouter`: flag 1
- `pathparams/gf.go` `gfGetRouterMap`: flag 1
- `pathparams/gf.go` `gfRouterMapSize`: quiet 1
- `pathparams/ginget.go` `ginParamsGet`: flag 1

## headers: request headers (net/http Header/UserAgent/Referer, gin GetHeader, echo via Request(), fiber Get/GetReqHeaders, fasthttp Request.Header.Peek/UserAgent/Referer, gf GetHeader); response headers and gin c.Get are not

- `headers/nethttp.go` `headerGet`: flag 1
- `headers/nethttp.go` `headerValues`: flag 1
- `headers/nethttp.go` `headerIndex`: flag 1
- `headers/nethttp.go` `userAgent`: flag 1
- `headers/nethttp.go` `referer`: flag 1
- `headers/nethttp.go` `headerMiddleware`: flag 1, quiet 1
- `headers/nethttp.go` `responseHeader`: quiet 1
- `headers/nethttp.go` `headerPresent`: quiet 1
- `headers/gin.go` `ginGetHeader`: flag 1
- `headers/gin.go` `ginRequestHeader`: flag 1
- `headers/gin.go` `ginUserAgent`: flag 1
- `headers/gin.go` `ginResponseHeader`: quiet 1
- `headers/gin.go` `ginContextStore`: quiet 1
- `headers/echo.go` `echoHeader`: flag 1
- `headers/echo.go` `echoReferer`: flag 1
- `headers/echo.go` `echoHeaderPresent`: quiet 1
- `headers/fasthttp.go` `fasthttpPeek`: flag 1
- `headers/fasthttp.go` `fasthttpUserAgent`: flag 1
- `headers/fasthttp.go` `fasthttpReferer`: flag 1
- `headers/fasthttp.go` `fasthttpResponseHeader`: quiet 1
- `headers/fiber.go` `fiberGet`: flag 1
- `headers/fiber.go` `fiberGetDefault`: flag 1
- `headers/fiber.go` `fiberGetReqHeaders`: flag 1
- `headers/fiber.go` `fiberRespHeader`: quiet 1
- `headers/gf.go` `gfGetHeader`: flag 1
- `headers/gf.go` `gfEmbeddedHeader`: flag 1
- `headers/gf.go` `gfHeaderPresent`: quiet 1

## grpcmetadata: gRPC incoming metadata (FromIncomingContext, ValueFromIncomingContext); outgoing metadata is not a source

- `grpcmetadata/grpcmetadata.go` `incomingGet`: flag 1
- `grpcmetadata/grpcmetadata.go` `incomingIndex`: flag 1
- `grpcmetadata/grpcmetadata.go` `incomingValue`: flag 1
- `grpcmetadata/grpcmetadata.go` `outgoing`: quiet 1
- `grpcmetadata/grpcmetadata.go` `incomingPresent`: quiet 1
- `grpcmetadata/copy.go` `copied`: flag 1, quiet 1
- `grpcmetadata/copy.go` `everyValue`: flag 1

## clientip: client address (net/http RemoteAddr, gin ClientIP/RemoteIP, echo RealIP, fiber IP/IPs, fasthttp RemoteIP/RemoteAddr, gf GetClientIp/GetRemoteIp)

- `clientip/nethttp.go` `remoteAddr`: flag 1
- `clientip/nethttp.go` `remoteHost`: flag 1
- `clientip/nethttp.go` `remoteAddrMiddleware`: flag 1
- `clientip/nethttp.go` `remotePrivate`: quiet 1
- `clientip/gin.go` `ginClientIP`: flag 1
- `clientip/gin.go` `ginRemoteIP`: flag 1
- `clientip/gin.go` `ginIPFamily`: quiet 1
- `clientip/echo.go` `echoRealIP`: flag 1
- `clientip/echo.go` `echoHasRealIP`: quiet 1
- `clientip/fasthttp.go` `fasthttpRemoteIP`: flag 1
- `clientip/fasthttp.go` `fasthttpRemoteAddr`: flag 1
- `clientip/fasthttp.go` `fasthttpLoopback`: quiet 1
- `clientip/fiber.go` `fiberIP`: flag 1
- `clientip/fiber.go` `fiberIPs`: flag 1
- `clientip/fiber.go` `fiberIPCount`: quiet 1
- `clientip/gf.go` `gfClientIp`: flag 1
- `clientip/gf.go` `gfRemoteIp`: flag 1
- `clientip/gf.go` `gfRemoteAddr`: flag 1
- `clientip/gf.go` `gfHasClientIp`: quiet 1

## prometheusapis: every client_golang sink method on Counter/Gauge/Histogram/SummaryVec, Labels literal and variable

- `prometheusapis/prometheusapis.go` `withLabelValues`: flag 4, quiet 4
- `prometheusapis/prometheusapis.go` `with`: flag 4, quiet 2
- `prometheusapis/prometheusapis.go` `getMetric`: flag 4, quiet 2
- `prometheusapis/prometheusapis.go` `curry`: flag 4, quiet 6
- `prometheusapis/prometheusapis.go` `labelsVariable`: flag 2, quiet 1
- `prometheusapis/const.go` `constMetrics`: flag 10, quiet 1
- `prometheusapis/const.go` `vectors`: flag 13, quiet 1
- `prometheusapis/const.go` `secondValue`: flag 1

## otel: OTel metric.WithAttributes / WithAttributeSet passed to Add/Record

- `otel/otel.go` `withAttributes`: flag 5, quiet 3
- `otel/otel.go` `withAttributeSet`: flag 2, quiet 1
- `otel/otel.go` `attributeSlice`: flag 1, quiet 1
- `otel/otel.go` `record`: flag 1
- `otel/more.go` `more.gauges`: flag 3, quiet 1
- `otel/more.go` `more.secondOption`: flag 1
- `otel/more.go` `observe`: flag 2, quiet 1
- `otel/more.go` `observeInt`: flag 1
- `otel/more.go` `observeFloat`: flag 1
- `otel/more.go` `more.literal`: flag 1, quiet 1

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
- `tracking_locals/locals.go` `nextIteration`: flag 1
- `tracking_locals/transforms.go` `escapes`: flag 7
- `tracking_locals/transforms.go` `addresses`: flag 7
- `tracking_locals/transforms.go` `builders`: flag 7, quiet 1

## tracking_calls: in-package calls: args, returns, multi-results, helper sinks

- `tracking_calls/calls.go` `viaReturn`: flag 1
- `tracking_calls/calls.go` `viaMultiReturn`: flag 1, quiet 1
- `tracking_calls/calls.go` `observe`: flag 1
- `tracking_calls/calls.go` `recorder.record`: flag 1
- `tracking_calls/calls.go` `observeMethod`: quiet 1
- `tracking_calls/calls.go` `recordRequest`: flag 1
- `tracking_calls/calls.go` `inner`: flag 1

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

## tracking_closures: closures, defer, func values, method value, funcs stored in struct fields

- `tracking_closures/closures.go` `captured`: flag 1
- `tracking_closures/closures.go` `deferred`: flag 1
- `tracking_closures/closures.go` `deferredArgs`: flag 1
- `tracking_closures/closures.go` `funcValue`: flag 1
- `tracking_closures/closures.go` `funcValueBounded`: quiet 1
- `tracking_closures/closures.go` `Middleware.Wrap`: flag 1, quiet 1
- `tracking_closures/closures.go` `methodValue`: flag 1
- `tracking_closures/closures.go` `collector.ServeHTTP`: flag 1
- `tracking_closures/closures.go` `boundedCollector.ServeHTTP`: quiet 1
- `tracking_closures/closures.go` `globalLabeler`: flag 1
- `tracking_closures/closures.go` `NewWithOptions`: flag 1
- `tracking_closures/closures.go` `Hooks.ServeHTTP`: quiet 1

## branches: branch merges and template-with-raw-fallback

- `branches/branches.go` `emptyFallback`: flag 1
- `branches/branches.go` `templateOrRaw`: flag 1
- `branches/branches.go` `configFlag`: flag 1
- `branches/branches.go` `switchDefault`: flag 1
- `branches/branches.go` `viaHelper`: flag 1
- `branches/branches.go` `allBounded`: quiet 1
- `branches/branches.go` `templateOrConstant`: quiet 1
- `branches/branches.go` `rawOnlyLogged`: quiet 1

## writethrough: functions of the package that write into a parameter's slice or map (the caller's argument holds the write)

- `writethrough/writethrough.go` `fillSlice`: flag 1
- `writethrough/writethrough.go` `fillSliceConstant`: quiet 1
- `writethrough/writethrough.go` `fillMap`: flag 1

## crosspkg: concrete functions and methods of other packages (source side `crosspkg/reqinfo`, sink side `crosspkg/metrics`, callers `crosspkg/caller`)

The helper packages are run as their own roots (their sinks stay quiet) and are analyzed again as dependencies of `crosspkg/caller`.

- `crosspkg/metrics/metrics.go` `Observe`: quiet 1
- `crosspkg/metrics/metrics.go` `ObserveStatus`: quiet 1
- `crosspkg/metrics/metrics.go` `Recorder.Record`: quiet 1
- `crosspkg/caller/caller.go` `sourceHelper`: flag 1
- `crosspkg/caller/caller.go` `sourceHelperChain`: flag 1
- `crosspkg/caller/caller.go` `sourceMultiResult`: flag 1
- `crosspkg/caller/caller.go` `sourceMethod`: flag 1
- `crosspkg/caller/caller.go` `constantHelper`: quiet 1
- `crosspkg/caller/caller.go` `normalizedHelper`: quiet 1
- `crosspkg/caller/caller.go` `sourceInterface`: quiet 1
- `crosspkg/caller/caller.go` `sinkHelper`: flag 1
- `crosspkg/caller/caller.go` `sinkHelperChain`: flag 1
- `crosspkg/caller/caller.go` `sinkHelperParam`: flag 1, quiet 1
- `crosspkg/caller/caller.go` `sinkMethod`: flag 1
- `crosspkg/caller/caller.go` `sinkHelperBounded`: quiet 2
- `crosspkg/caller/caller.go` `sinkInterface`: quiet 1
- `crosspkg/caller/caller.go` `bothSides`: flag 1
- `crosspkg/caller/caller.go` `observeLocal`: flag 1
- `crosspkg/caller/requests.go` `newCall`: quiet 2
- `crosspkg/caller/requests.go` `returnedURL`: flag 1
- `crosspkg/caller/requests.go` `returnedHeader`: flag 1, quiet 1
- `crosspkg/caller/requests.go` `returnedRequest`: flag 1, quiet 1
- `crosspkg/caller/requests.go` `rememberedURL`: flag 1
- `crosspkg/caller/requests.go` `written`: flag 2, quiet 2
- `crosspkg/caller/requests.go` `joined`: flag 2, quiet 1
- `crosspkg/caller/requests.go` `generic`: flag 1, quiet 1
- `crosspkg/caller/requests.go` `remembered`: flag 1
- `crosspkg/caller/requests.go` `observedPair`: flag 2, quiet 1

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
- `guards/more.go` `rangeContinue`: quiet 1
- `guards/more.go` `allowlistCompositeKey`: quiet 1
- `guards/more.go` `lengthCheck`: flag 1
- `guards/allowlists.go` `exportedMap`: flag 1
- `guards/allowlists.go` `grow`: flag 1
- `guards/allowlists.go` `recursiveKeys`: flag 1
- `guards/allowlists.go` `sharedMap`: flag 1
- `guards/allowlists.go` `aliasedMap`: flag 1
- `guards/allowlists.go` `replacedMap`: flag 1
- `guards/allowlists.go` `localMap`: flag 2
- `guards/allowlists.go` `notListed`: flag 2
- `guards/allowlists.go` `partListed`: flag 1
- `guards/allowlists.go` `mixedMap`: flag 1
- `guards/allowlists.go` `router.ServeHTTP`: quiet 2
- `guards/allowlists.go` `router.check`: quiet 1
- `guards/allowlists.go` `interfaceKeys`: quiet 1
- `guards/allowlists.go` `returnedMap`: flag 1
- `guards/allowlists.go` `boxedMap`: flag 1
- `guards/allowlists.go` `prefixedKeys`: flag 1
- `guards/allowlists.go` `cleanedKeys`: flag 1
- `guards/allowlists.go` `cleanedConstantKeys`: quiet 1
- `guards/allowlists.go` `loweredKeys`: flag 1
- `guards/allowlists.go` `listedKeys`: flag 1
- `guards/allowlists.go` `listedConstantKeys`: quiet 1
- `guards/allowlists.go` `filledInKeys`: flag 1
- `guards/allowlists.go` `assignedLaterKeys`: flag 1
- `guards/constants.go` `constantFirst`: flag 1, quiet 1
- `guards/constants.go` `negated`: flag 1, quiet 1
- `guards/constants.go` `convertedValue`: quiet 2
- `guards/constants.go` `concatenated`: quiet 3
- `guards/constants.go` `equalToClient`: flag 1
- `guards/constants.go` `firstByte`: flag 1
- `guards/constants.go` `onePath`: flag 1
- `guards/constants.go` `staleCheck`: flag 1
- `guards/constants.go` `negatedVariable`: flag 1, quiet 1
- `guards/constants.go` `recordParameter`: flag 2, quiet 1

## outgoing: client requests (NewRequest, RoundTrip, resp.Request) and their headers and RemoteAddr are not sources

- `outgoing/outgoing.go` `newRequest`: quiet 2
- `outgoing/outgoing.go` `plainNewRequest`: quiet 1
- `outgoing/outgoing.go` `instrumentedTransport.RoundTrip`: quiet 1
- `outgoing/outgoing.go` `instrument`: quiet 1
- `outgoing/outgoing.go` `get`: quiet 1
- `outgoing/outgoing.go` `outgoingHeaders`: quiet 3
- `outgoing/outgoing.go` `headerTransport.RoundTrip`: quiet 1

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

## crosspkg/requests: 

- `crosspkg/requests/requests.go` `ObservePair`: quiet 1

## request_origin: where a request comes from

- `request_origin/origin.go` `either`: flag 1
- `request_origin/origin.go` `cloned`: flag 1
- `request_origin/origin.go` `copied`: flag 1
- `request_origin/origin.go` `inField`: flag 1, quiet 1
- `request_origin/origin.go` `inResultField`: flag 1, quiet 1
- `request_origin/origin.go` `urlVariable`: flag 1
- `request_origin/origin.go` `headerVariable`: flag 1
- `request_origin/origin.go` `helperURL`: flag 1, quiet 1
- `request_origin/origin.go` `observe`: flag 1
- `request_origin/origin.go` `inInterface`: flag 1
- `request_origin/origin.go` `inClosure`: flag 1
- `request_origin/origin.go` `reportCurrent`: flag 1
- `request_origin/origin.go` `Exported`: flag 2
- `request_origin/origin.go` `registered`: flag 1
- `request_origin/origin.go` `setUp`: flag 1
- `request_origin/origin.go` `outgoingHelper`: quiet 2
- `request_origin/origin.go` `literal`: quiet 1
- `request_origin/origin.go` `outgoingClone`: quiet 2
- `request_origin/origin.go` `observeOutgoing`: quiet 1
- `request_origin/origin.go` `outgoingEither`: quiet 1
- `request_origin/origin.go` `outgoingInInterface`: quiet 1
- `request_origin/origin.go` `outgoingInClosure`: quiet 1
- `request_origin/origin.go` `outgoingReassigned`: quiet 1
- `request_origin/origin.go` `outgoingPointers`: quiet 1
- `request_origin/origin.go` `outgoingGlobal`: quiet 1
- `request_origin/origin.go` `outgoingLoop`: quiet 1
- `request_origin/origin.go` `outgoingSecond`: quiet 1

## tracking_funcs: calls through func values

- `tracking_funcs/funcs.go` `chosen`: flag 1
- `tracking_funcs/funcs.go` `converted`: flag 1
- `tracking_funcs/funcs.go` `fromInterface`: flag 1
- `tracking_funcs/funcs.go` `returned`: flag 1
- `tracking_funcs/funcs.go` `returnedPair`: flag 1, quiet 1
- `tracking_funcs/funcs.go` `passed`: flag 1
- `tracking_funcs/funcs.go` `capturedFunc`: flag 1
- `tracking_funcs/funcs.go` `capturedVariable`: flag 1
- `tracking_funcs/funcs.go` `fromGlobal`: flag 1
- `tracking_funcs/funcs.go` `fromResultField`: flag 1
- `tracking_funcs/funcs.go` `methodValue`: flag 1
- `tracking_funcs/funcs.go` `methodExpression`: flag 1
- `tracking_funcs/funcs.go` `observe`: flag 1
- `tracking_funcs/funcs.go` `safeOnly`: quiet 1
- `tracking_funcs/funcs.go` `methodOfFunc`: flag 1

## tracking_globals: package-level variables

- `tracking_globals/globals.go` `report`: flag 1
- `tracking_globals/globals.go` `reportHost`: flag 1
- `tracking_globals/globals.go` `reportAgent`: flag 1, quiet 1
- `tracking_globals/globals.go` `reportByKey`: flag 1
- `tracking_globals/globals.go` `viaInitialized`: flag 1
- `tracking_globals/globals.go` `reportRegion`: quiet 1

## tracking_recursion: recursive functions

- `tracking_recursion/recursion.go` `selfCall`: flag 1
- `tracking_recursion/recursion.go` `constantOnly`: quiet 1
- `tracking_recursion/recursion.go` `mutual`: flag 1
- `tracking_recursion/recursion.go` `writes`: flag 1
- `tracking_recursion/recursion.go` `observe`: flag 1
- `tracking_recursion/recursion.go` `threeCycle`: flag 2, quiet 1

## tracking_values: expressions a value passes through

- `tracking_values/values.go` `namedType`: flag 1
- `tracking_values/values.go` `namedLabels`: flag 1
- `tracking_values/values.go` `inAny`: flag 1
- `tracking_values/values.go` `inAnyCommaOk`: flag 1
- `tracking_values/values.go` `narrowed`: flag 1
- `tracking_values/values.go` `widened`: flag 1
- `tracking_values/values.go` `smallest`: flag 1
- `tracking_values/values.go` `largest`: flag 1
- `tracking_values/values.go` `generic`: flag 1
- `tracking_values/values.go` `cutOff`: flag 1
- `tracking_values/values.go` `arrayElement`: flag 1
- `tracking_values/values.go` `arrayOfSlice`: flag 1
- `tracking_values/values.go` `resultField`: flag 1, quiet 1
- `tracking_values/values.go` `pointer`: flag 1
- `tracking_values/values.go` `rangeOverSlice`: flag 1
- `tracking_values/values.go` `rangeOverHeader`: flag 1
- `tracking_values/values.go` `headerCommaOk`: flag 1
- `tracking_values/values.go` `errorText`: quiet 2
- `tracking_values/values.go` `numbers`: quiet 2
- `tracking_values/values.go` `setInLoop`: flag 1

## tracking_writes: writes that reach the container of a label

- `tracking_writes/writes.go` `throughSlice`: flag 1
- `tracking_writes/writes.go` `throughConversion`: flag 1
- `tracking_writes/writes.go` `throughPointer`: flag 1
- `tracking_writes/writes.go` `throughEither`: flag 2
- `tracking_writes/writes.go` `throughInterface`: flag 1, quiet 1
- `tracking_writes/writes.go` `throughTwo`: flag 1
- `tracking_writes/writes.go` `helperReads`: flag 1
- `tracking_writes/writes.go` `outParameter`: flag 1
- `tracking_writes/writes.go` `throughField`: flag 1
- `tracking_writes/writes.go` `captured`: flag 1
- `tracking_writes/writes.go` `capturedTwice`: flag 1
- `tracking_writes/writes.go` `capturedMap`: flag 1
- `tracking_writes/writes.go` `capturedField`: flag 1, quiet 1
- `tracking_writes/writes.go` `capturedConstant`: quiet 1
- `tracking_writes/writes.go` `builderValue`: flag 1
- `tracking_writes/writes.go` `builderField`: flag 1
- `tracking_writes/writes.go` `builderGlobal`: flag 1

## messages: the text of warnings

- `messages/a.go` `inSourceOrder`: flag 1
- `messages/a.go` `readTwice`: flag 1
- `messages/a.go` `sameKind`: flag 1
- `messages/a.go` `observe`: flag 1
- `messages/a.go` `twoHelpers`: flag 1
- `messages/a.go` `sinkHelper`: flag 1
- `messages/a.go` `multiLineCall`: flag 1
- `messages/a.go` `many`: flag 1

## testfiles: _test.go files are not read

- `testfiles/a.go` `record`: quiet 1
- `testfiles/a.go` `recordCurrent`: quiet 1
- `testfiles/a.go` `recordLabel`: quiet 1
- `testfiles/a.go` `handler`: flag 1
- `testfiles/a.go` `testedHandler`: flag 1
- `testfiles/a_test.go`: nothing is reported

## suppression: //cardinalint:ignore <reason>

`noReasonAbove`, `noReasonSameLine` and `oneWithoutReason` also expect one `cardinalint:ignore needs a reason` diagnostic each (486 expected diagnostics in all).

- `suppression/suppression.go` `lineAbove`: quiet 1
- `suppression/suppression.go` `sameLine`: quiet 1
- `suppression/suppression.go` `noReasonAbove`: flag 1
- `suppression/suppression.go` `noReasonSameLine`: flag 1
- `suppression/suppression.go` `tooFarAbove`: flag 1
- `suppression/suppression.go` `onlyOneSink`: flag 1, quiet 1
- `suppression/statements.go` `insideCall`: quiet 1
- `suppression/statements.go` `insideCallOwnLine`: quiet 1
- `suppression/statements.go` `firstLine`: quiet 1
- `suppression/statements.go` `lastLine`: quiet 1
- `suppression/statements.go` `aboveMultiLine`: quiet 1
- `suppression/statements.go` `chained`: quiet 1
- `suppression/statements.go` `longReason`: quiet 1
- `suppression/statements.go` `several`: flag 1, quiet 1
- `suppression/statements.go` `oneWithoutReason`: quiet 1
- `suppression/statements.go` `trailing`: flag 1, quiet 1
- `suppression/statements.go` `trailingMultiLine`: flag 1, quiet 1
- `suppression/statements.go` `openingBrace`: flag 3
- `suppression/statements.go` `lastInBlock`: flag 2, quiet 1
- `suppression/statements.go` `documented`: flag 1
- `suppression/statements.go` `ifHeader`: flag 4, quiet 3
- `suppression/statements.go` `loops`: flag 2, quiet 4
- `suppression/statements.go` `labeled`: flag 2, quiet 1
- `suppression/statements.go` `switches`: flag 3, quiet 5
- `suppression/statements.go` `selects`: flag 2, quiet 1
- `suppression/statements.go` `closures`: flag 4, quiet 5
- `suppression/statements.go` `declared`: flag 1, quiet 4
- `suppression/statements.go` `single`: quiet 1
- `suppression/statements.go` `notCovered`: flag 1
- `suppression/statements.go` `grouped`: quiet 1
- `suppression/statements.go` `grouped2`: flag 1
- `suppression/statements.go` `handler`: flag 1
- `suppression/more.go` `onceIgnored`: flag 2
- `suppression/more.go` `build`: flag 1
- `suppression/more.go` `elseBranch`: flag 1, quiet 3
- `suppression/more.go` `multiLineHeader`: flag 1, quiet 2
- `suppression/more.go` `typeSwitch`: flag 2, quiet 1
- `suppression/more.go` `multiLineCase`: flag 1, quiet 3
- `suppression/more.go` `received`: flag 2, quiet 1
- `suppression/more.go` `nested`: flag 2, quiet 1
- `suppression/more.go` `assigned`: flag 2, quiet 2
- `suppression/more.go` `sameLineTwice`: quiet 2
- `suppression/more.go` `rangeFunc`: flag 1, quiet 1
- `suppression/more.go` `helper`: flag 1
- `suppression/more.go` `immediately`: quiet 1
- `suppression/more.go` `afterConst`: flag 1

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

## realbugs/dskit: real bug: cluster label read in package clusterutil (header / incoming gRPC metadata), recorded when not in the allowlist

- `realbugs/dskit/middleware/http_cluster.go` `checkClusterFromRequest`: flag 1, quiet 2 ([evidence](https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/middleware/http_cluster.go#L189))
- `realbugs/dskit/middleware/grpc_cluster.go` `checkClusterFromIncomingContext`: flag 1, quiet 2 ([evidence](https://github.com/grafana/dskit/blob/238db5271da146d72ed23ab316fc3f65742058e5/middleware/grpc_cluster.go#L135))

## fpguards/sei: guarded FP: allowlist-map RPC method buckets

- `fpguards/sei/sei.go` `limiter.ServeHTTP`: quiet 1 ([evidence](https://github.com/sei-protocol/sei-chain/blob/7f73ff2578ecb2268d7b0bc0e57aa86ad76b6d50/ratelimiter/method_bucket.go#L81))

## fpguards/scion: guarded FP: switch normalizer returning constants

- `fpguards/scion/scion.go` `registrationServer.ServeHTTP`: quiet 1 ([evidence](https://github.com/scionproto/scion/blob/79114546b840eb451120d33d4a53ffd786227ff3/control/segreg/grpc/registration_server.go#L200))

## fpguards/bloodhound: guarded FP: route template or constant

- `fpguards/bloodhound/bloodhound.go` `MetricsMiddleware`: quiet 2 ([evidence](https://github.com/SpecterOps/BloodHound/blob/9045c573f770909ad32e17b3aff114484d09e327/cmd/api/src/api/middleware/middleware.go#L363))

## fpguards/fiberprometheus: guarded FP: c.Route().Path with raw c.Path() fallback, kept only if method+path is a key of a map built from App.GetRoutes()

- `fpguards/fiberprometheus/fiberprometheus.go` `FiberPrometheus.Middleware`: quiet 4 ([evidence](https://github.com/ansrivas/fiberprometheus/blob/df99695458927fe51d9a0611be6783880b066f70/middleware.go#L261))
