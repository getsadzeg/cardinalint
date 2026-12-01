package cardinalint

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// exprText renders the source expressions that SSA instructions come
// from, found by the positions go/ssa records: a selector's Sel, a call's
// Lparen, an index's Lbrack, a range statement's For.
type exprText struct {
	files []*ast.File
	byPos map[token.Pos]ast.Expr
}

func (t *exprText) at(pos token.Pos) string {
	if !pos.IsValid() {
		return ""
	}
	if t.byPos == nil {
		t.byPos = map[token.Pos]ast.Expr{}
		for _, f := range t.files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.SelectorExpr:
					t.byPos[n.Sel.Pos()] = n
				case *ast.CallExpr:
					t.byPos[n.Lparen] = n
				case *ast.IndexExpr:
					t.byPos[n.Lbrack] = n
				case *ast.RangeStmt:
					t.byPos[n.For] = n.X
				}
				return true
			})
		}
	}
	if e, ok := t.byPos[pos]; ok {
		// A raw string literal may hold line breaks.
		return strings.ReplaceAll(types.ExprString(e), "\n", " ")
	}
	return ""
}
