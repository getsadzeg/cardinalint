package fiberroute

import (
	"errors"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

// A request the server rejects before routing it reaches the ErrorHandler with
// the raw path. It takes a real connection: app.Test doesn't apply BodyLimit.
func TestRejectedRequest(t *testing.T) {
	type seen struct {
		path string
		code int
	}
	got := make(chan seen, 1)
	app := fiber.New(fiber.Config{
		BodyLimit:             10,
		DisableStartupMessage: true,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			s := seen{path: string([]byte(c.Route().Path))}
			var fe *fiber.Error
			if errors.As(err, &fe) {
				s.code = fe.Code
			}
			got <- s
			return c.SendStatus(500)
		},
	})
	app.Post("/up/:id", func(c *fiber.Ctx) error { return nil })
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go app.Listener(ln)
	defer app.Shutdown()

	for _, path := range []string{"/up/one", "/nowhere/two"} {
		conn, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		conn.SetDeadline(time.Now().Add(5 * time.Second))
		fmt.Fprintf(conn, "POST %s HTTP/1.1\r\nHost: x\r\nContent-Length: 100\r\n\r\n", path)
		select {
		case s := <-got:
			if s != (seen{path, 413}) {
				t.Errorf("POST %s: ErrorHandler saw %+v, want the raw path and 413", path, s)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("POST %s: ErrorHandler not called", path)
		}
		io.Copy(io.Discard, conn)
		conn.Close()
	}
}
