// Package gin is a minimal stub of github.com/gin-gonic/gin for analysistest.
// Signatures follow gin-gonic/gin v1.12.0 (context.go, gin.go, tree.go,
// response_writer.go).
package gin

import "net/http"

type HandlerFunc func(*Context)

type ResponseWriter interface {
	http.ResponseWriter
	Status() int
	Size() int
}

// Param is a single URL parameter, consisting of a key (the name from the
// route template) and a value (from the requested path).
type Param struct {
	Key   string
	Value string
}

// Params is a Param-slice, as returned by the router.
type Params []Param

// Get returns the value of the first Param which key matches the given name.
func (ps Params) Get(name string) (string, bool) {
	for _, entry := range ps {
		if entry.Key == name {
			return entry.Value, true
		}
	}
	return "", false
}

// ByName returns the value of the first Param which key matches the given name.
func (ps Params) ByName(name string) (va string) {
	va, _ = ps.Get(name)
	return
}

type Context struct {
	Request *http.Request
	Writer  ResponseWriter

	Params Params

	fullPath string
}

// FullPath returns a matched route full path, for example "/user/:id"
// (a route template). It returns "" for not found routes.
func (c *Context) FullPath() string { return c.fullPath }

func (c *Context) HandlerName() string { return "" }

func (c *Context) Next() {}

// Param returns the value of the URL param.
func (c *Context) Param(key string) string { return c.Params.ByName(key) }

// Get returns the value stored with c.Set (the context's key/value store),
// not a request header.
func (c *Context) Get(key any) (value any, exists bool) { return nil, false }

// GetHeader returns value from request headers.
func (c *Context) GetHeader(key string) string { return c.Request.Header.Get(key) }

// ClientIP implements one best effort algorithm to return the real client IP
// (X-Forwarded-For, X-Real-Ip, then RemoteAddr).
func (c *Context) ClientIP() string { return "" }

// RemoteIP parses the IP from Request.RemoteAddr.
func (c *Context) RemoteIP() string { return "" }
