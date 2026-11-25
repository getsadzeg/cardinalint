// Package gvar is a minimal stub of github.com/gogf/gf/v2/container/gvar for
// analysistest. Signatures follow gogf/gf v2.10.5 (container/gvar/gvar.go,
// gvar_basic.go).
package gvar

// Var is an universal variable type implementer.
type Var struct {
	value any
}

// New creates and returns a new Var with given `value`.
func New(value any, safe ...bool) *Var { return &Var{value: value} }

// String converts and returns `v` as string.
func (v *Var) String() string {
	s, _ := v.value.(string)
	return s
}
