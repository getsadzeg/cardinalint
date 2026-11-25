// Package gin is a minimal stub of github.com/gin-gonic/gin for analysistest.
// Signatures follow gin-gonic/gin v1.12.0 (context.go, gin.go, response_writer.go).
package gin

import "net/http"

type HandlerFunc func(*Context)

type ResponseWriter interface {
	http.ResponseWriter
	Status() int
	Size() int
}

type Context struct {
	Request *http.Request
	Writer  ResponseWriter

	fullPath string
}

// FullPath returns a matched route full path, for example "/user/:id"
// (a route template). It returns "" for not found routes.
func (c *Context) FullPath() string { return c.fullPath }

func (c *Context) HandlerName() string { return "" }

func (c *Context) Next() {}

func (c *Context) Param(key string) string { return "" }

func (c *Context) Get(key any) (value any, exists bool) { return nil, false }
