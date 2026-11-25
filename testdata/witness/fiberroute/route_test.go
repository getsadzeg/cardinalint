// Package fiberroute is a runtime witness for the fiber v2 cases in
// testdata/src/fiber: it shows what c.Route().Path holds for a matched and an
// unmatched request. It is its own module so fiber never enters the
// analyzer's go.mod; testdata is skipped by `go test ./...` at the root, so
// run it with `cd testdata/witness/fiberroute && go test -v ./...`.
package fiberroute

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

type seen struct {
	where  string
	path   string
	status int
	err    string
}

func newApp(log *[]seen) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			*log = append(*log, seen{"ErrorHandler", c.Route().Path, c.Response().StatusCode(), err.Error()})
			code := fiber.StatusInternalServerError
			var fe *fiber.Error
			if errors.As(err, &fe) {
				code = fe.Code
			}
			return c.SendStatus(code)
		},
	})
	app.Use(func(c *fiber.Ctx) error {
		err := c.Next()
		e := ""
		if err != nil {
			e = err.Error()
		}
		*log = append(*log, seen{"app.Use middleware after Next", c.Route().Path, c.Response().StatusCode(), e})
		return err
	})
	app.Get("/users/:id", func(c *fiber.Ctx) error {
		*log = append(*log, seen{"route handler", c.Route().Path, c.Response().StatusCode(), ""})
		return c.SendString("ok")
	})
	return app
}

// bareApp has no middleware, so an unmatched request reaches only the
// ErrorHandler.
func bareApp(log *[]seen) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			*log = append(*log, seen{"ErrorHandler (no middleware)", c.Route().Path, c.Response().StatusCode(), err.Error()})
			return c.SendStatus(fiber.StatusNotFound)
		},
	})
	app.Get("/users/:id", func(c *fiber.Ctx) error { return c.SendString("ok") })
	return app
}

// prefixApp mounts a middleware on "/api" that, like fiber's logger, runs
// the ErrorHandler itself before reading the status.
func prefixApp(log *[]seen) *fiber.App {
	app := fiber.New()
	app.Use("/api", func(c *fiber.Ctx) error {
		err := c.Next()
		e := ""
		if err != nil {
			e = err.Error()
			if herr := c.App().ErrorHandler(c, err); herr != nil {
				return herr
			}
		}
		*log = append(*log, seen{"app.Use(\"/api\") after ErrorHandler", c.Route().Path, c.Response().StatusCode(), e})
		return nil
	})
	app.Get("/api/users/:id", func(c *fiber.Ctx) error { return c.SendString("ok") })
	return app
}

func run(t *testing.T, app *fiber.App, log *[]seen, target string) []seen {
	t.Helper()
	*log = nil
	resp, err := app.Test(httptest.NewRequest("GET", target, nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range *log {
		t.Logf("%-6s %-24s %-32s Route().Path=%q status=%d err=%q", "GET", target, s.where, s.path, s.status, s.err)
	}
	t.Logf("%-6s %-24s final response status=%d", "GET", target, resp.StatusCode)
	return *log
}

func find(t *testing.T, log []seen, where string) seen {
	t.Helper()
	for _, s := range log {
		if s.where == where {
			return s
		}
	}
	t.Fatalf("no observation from %q", where)
	return seen{}
}

func TestRoutePath(t *testing.T) {
	var log []seen
	app := newApp(&log)

	matched := run(t, app, &log, "/users/42")
	if got := find(t, matched, "route handler").path; got != "/users/:id" {
		t.Errorf("matched, route handler: Route().Path = %q, want template", got)
	}
	if got := find(t, matched, "app.Use middleware after Next").path; got != "/users/:id" {
		t.Errorf("matched, middleware: Route().Path = %q, want template", got)
	}

	unmatched := run(t, app, &log, "/no/such/route-8f3a")
	mw := find(t, unmatched, "app.Use middleware after Next")
	if mw.path != "/" {
		t.Errorf("unmatched, middleware: Route().Path = %q, want the middleware's own mount path %q", mw.path, "/")
	}
	if mw.status == fiber.StatusNotFound {
		t.Errorf("unmatched, middleware: status is already 404 after Next; expected the 404 to arrive only as the returned error")
	}
	if got := find(t, unmatched, "ErrorHandler").path; got != "/" {
		t.Errorf("unmatched, ErrorHandler behind middleware: Route().Path = %q, want %q", got, "/")
	}

	var bareLog []seen
	bare := run(t, bareApp(&bareLog), &bareLog, "/no/such/route-8f3a")
	if got := find(t, bare, "ErrorHandler (no middleware)").path; got != "/no/such/route-8f3a" {
		t.Errorf("unmatched, ErrorHandler without middleware: Route().Path = %q, want the raw path", got)
	}

	var prefixLog []seen
	prefixed := run(t, prefixApp(&prefixLog), &prefixLog, "/api/no/such/route-8f3a")
	p := find(t, prefixed, "app.Use(\"/api\") after ErrorHandler")
	if p.path != "/api" || p.status != fiber.StatusNotFound {
		t.Errorf("unmatched under /api: Route().Path = %q status = %d, want %q and 404", p.path, p.status, "/api")
	}
}
