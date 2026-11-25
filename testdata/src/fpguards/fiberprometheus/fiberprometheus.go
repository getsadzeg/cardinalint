// Package fiberprometheus is a minimized rewrite of ansrivas/fiberprometheus
// Middleware. The path label is c.Route().Path, falling back to the raw
// c.Path() when the route path is "/" (what an app.Use middleware sees for a
// request that matched no route). Before any sink, method+" "+path must be a
// key of registeredRoutes, a map built once from App.GetRoutes(); otherwise
// the middleware returns without recording. Values that pass are registered
// route paths, so every sink here is bounded.
//
// Minimized: utils.CopyString wrappers, skip paths, ignored status codes and
// the exemplar branch are left out; CopyString is an identity copy, so
// dropping it keeps the raw fallback visible.
//
// route path: https://github.com/ansrivas/fiberprometheus/blob/df99695458927fe51d9a0611be6783880b066f70/middleware.go#L236-L241
// guard:      https://github.com/ansrivas/fiberprometheus/blob/df99695458927fe51d9a0611be6783880b066f70/middleware.go#L249-L263
// sink:       https://github.com/ansrivas/fiberprometheus/blob/df99695458927fe51d9a0611be6783880b066f70/middleware.go#L289
// sink:       https://github.com/ansrivas/fiberprometheus/blob/df99695458927fe51d9a0611be6783880b066f70/middleware.go#L295
package fiberprometheus

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
)

type FiberPrometheus struct {
	requestsTotal    *prometheus.CounterVec
	requestDuration  *prometheus.HistogramVec
	requestInFlight  *prometheus.GaugeVec
	registeredRoutes map[string]struct{}
	routesOnce       sync.Once
}

func New() *FiberPrometheus {
	return &FiberPrometheus{
		requestsTotal:   prometheus.NewCounterVec(prometheus.CounterOpts{Name: "requests_total"}, []string{"status_code", "method", "path"}),
		requestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "request_duration_seconds"}, []string{"status_code", "method", "path"}),
		requestInFlight: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "requests_in_progress_total"}, []string{"method"}),
	}
}

func (ps *FiberPrometheus) Middleware(ctx *fiber.Ctx) error {
	method := ctx.Method()

	ps.requestInFlight.WithLabelValues(method).Inc()
	defer func() {
		ps.requestInFlight.WithLabelValues(method).Dec()
	}()

	start := time.Now()

	err := ctx.Next()

	routePath := ctx.Route().Path

	if routePath == "/" {
		routePath = ctx.Path()
	}

	if routePath != "" && routePath != "/" {
		routePath = normalizePath(routePath)
	}

	ps.routesOnce.Do(func() {
		ps.registeredRoutes = make(map[string]struct{})
		for _, r := range ctx.App().GetRoutes(true) {
			p := r.Path
			if p != "" && p != "/" {
				p = normalizePath(p)
			}
			ps.registeredRoutes[r.Method+" "+p] = struct{}{}
		}
	})

	if _, ok := ps.registeredRoutes[method+" "+routePath]; !ok {
		return err
	}

	status := fiber.StatusInternalServerError
	if err != nil {
		if e, ok := err.(*fiber.Error); ok {
			status = e.Code
		}
	} else {
		status = ctx.Response().StatusCode()
	}

	statusCode := strconv.Itoa(status)

	ps.requestsTotal.WithLabelValues(statusCode, method, routePath).Inc()

	elapsed := float64(time.Since(start).Nanoseconds()) / 1e9
	ps.requestDuration.WithLabelValues(statusCode, method, routePath).Observe(elapsed)

	return err
}

func normalizePath(routePath string) string {
	normalized := strings.TrimRight(routePath, "/")
	if normalized == "" {
		return "/"
	}
	return normalized
}
