// Package fiberroute is a runtime witness for the fiber v2 cases in
// testdata/src/fiber: it shows what c.Route().Path holds for a matched and an
// unmatched request, and what error the ErrorHandler receives: for an
// unknown path a fresh *fiber.Error with Code 404 (so errors.As and a type
// assertion see 404, but errors.Is(err, fiber.ErrNotFound) is false), and
// for a path registered only under another method fiber.ErrMethodNotAllowed
// (405), with Route().Path still raw or "/". It is its own module so fiber
// never enters the analyzer's go.mod; testdata is skipped by `go test ./...` at the root, so
// run it with `cd testdata/witness/fiberroute && go test -v ./...`.
package fiberroute

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

type seen struct {
	where  string
	path   string
	status int
	err    string
	ei     *errInfo // set in ErrorHandlers only
}

// errInfo records how the error checks an ErrorHandler might use see err.
type errInfo struct {
	isNotFound         bool // errors.Is(err, fiber.ErrNotFound)
	isMethodNotAllowed bool // errors.Is(err, fiber.ErrMethodNotAllowed)
	asCode             int  // fe.Code after errors.As(err, &fe); 0 if it fails
	assertCode         int  // err.(*fiber.Error).Code; 0 if the assertion fails
}

func inspect(err error) *errInfo {
	ei := &errInfo{
		isNotFound:         errors.Is(err, fiber.ErrNotFound),
		isMethodNotAllowed: errors.Is(err, fiber.ErrMethodNotAllowed),
	}
	var fe *fiber.Error
	if errors.As(err, &fe) {
		ei.asCode = fe.Code
	}
	if ta, ok := err.(*fiber.Error); ok {
		ei.assertCode = ta.Code
	}
	return ei
}

func newApp(log *[]seen) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			*log = append(*log, seen{"ErrorHandler", c.Route().Path, c.Response().StatusCode(), err.Error(), inspect(err)})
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
		*log = append(*log, seen{"app.Use middleware after Next", c.Route().Path, c.Response().StatusCode(), e, nil})
		return err
	})
	app.Get("/users/:id", func(c *fiber.Ctx) error {
		*log = append(*log, seen{"route handler", c.Route().Path, c.Response().StatusCode(), "", nil})
		return c.SendString("ok")
	})
	return app
}

// bareApp has no middleware, so an unmatched request reaches only the
// ErrorHandler.
func bareApp(log *[]seen) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			ei := inspect(err)
			*log = append(*log, seen{"ErrorHandler (no middleware)", c.Route().Path, c.Response().StatusCode(), err.Error(), ei})
			return c.SendStatus(ei.asCode)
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
		*log = append(*log, seen{"app.Use(\"/api\") after ErrorHandler", c.Route().Path, c.Response().StatusCode(), e, nil})
		return nil
	})
	app.Get("/api/users/:id", func(c *fiber.Ctx) error { return c.SendString("ok") })
	return app
}

func run(t *testing.T, app *fiber.App, log *[]seen, target string, method ...string) []seen {
	t.Helper()
	m := "GET"
	if len(method) > 0 {
		m = method[0]
	}
	*log = nil
	resp, err := app.Test(httptest.NewRequest(m, target, nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range *log {
		line := fmt.Sprintf("%-6s %-24s %-32s Route().Path=%q status=%d err=%q", m, target, s.where, s.path, s.status, s.err)
		if s.ei != nil {
			line += fmt.Sprintf(" errors.Is(ErrNotFound)=%t errors.Is(ErrMethodNotAllowed)=%t errors.As code=%d assertion code=%d",
				s.ei.isNotFound, s.ei.isMethodNotAllowed, s.ei.asCode, s.ei.assertCode)
		}
		t.Log(line)
	}
	t.Logf("%-6s %-24s final response status=%d", m, target, resp.StatusCode)
	return *log
}

// checkErr asserts what the ErrorHandler's err looks like for a 404 or 405:
// errors.As and a type assertion see the code; errors.Is matches
// ErrMethodNotAllowed for 405 but never ErrNotFound, because the router
// builds a fresh *fiber.Error for 404.
func checkErr(t *testing.T, what string, s seen, code int) {
	t.Helper()
	want := errInfo{isNotFound: false, isMethodNotAllowed: code == 405, asCode: code, assertCode: code}
	if *s.ei != want {
		t.Errorf("%s: err = %q, checks %+v, want %+v", what, s.err, *s.ei, want)
	}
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
	eh := find(t, unmatched, "ErrorHandler")
	if eh.path != "/" {
		t.Errorf("unmatched, ErrorHandler behind middleware: Route().Path = %q, want %q", eh.path, "/")
	}
	checkErr(t, "unmatched, ErrorHandler behind middleware", eh, 404)

	var bareLog []seen
	bare := run(t, bareApp(&bareLog), &bareLog, "/no/such/route-8f3a")
	be := find(t, bare, "ErrorHandler (no middleware)")
	if be.path != "/no/such/route-8f3a" {
		t.Errorf("unmatched, ErrorHandler without middleware: Route().Path = %q, want the raw path", be.path)
	}
	checkErr(t, "unmatched, ErrorHandler without middleware", be, 404)

	// 405: the path exists, but only for GET.
	notAllowed := run(t, app, &log, "/users/42", "POST")
	if got := find(t, notAllowed, "app.Use middleware after Next").path; got != "/" {
		t.Errorf("405, middleware: Route().Path = %q, want %q", got, "/")
	}
	ne := find(t, notAllowed, "ErrorHandler")
	if ne.path != "/" {
		t.Errorf("405, ErrorHandler behind middleware: Route().Path = %q, want %q", ne.path, "/")
	}
	checkErr(t, "405, ErrorHandler behind middleware", ne, 405)

	bareNotAllowed := run(t, bareApp(&bareLog), &bareLog, "/users/42", "POST")
	bn := find(t, bareNotAllowed, "ErrorHandler (no middleware)")
	if bn.path != "/users/42" {
		t.Errorf("405, ErrorHandler without middleware: Route().Path = %q, want the raw path", bn.path)
	}
	checkErr(t, "405, ErrorHandler without middleware", bn, 405)

	var prefixLog []seen
	prefixed := run(t, prefixApp(&prefixLog), &prefixLog, "/api/no/such/route-8f3a")
	p := find(t, prefixed, "app.Use(\"/api\") after ErrorHandler")
	if p.path != "/api" || p.status != fiber.StatusNotFound {
		t.Errorf("unmatched under /api: Route().Path = %q status = %d, want %q and 404", p.path, p.status, "/api")
	}
}
