package check_message

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/alishashelby/log-linter/pkg/analyzer/checkers"
	"golang.org/x/tools/go/analysis"
)

func ExtractMessage(expr ast.Expr, pass *analysis.Pass) (string, bool) {
	switch v := expr.(type) {

	case *ast.BasicLit:
		if v.Kind == token.STRING {
			return checkers.UnquoteStringLiteral(v)
		}

	case *ast.BinaryExpr:
		if v.Op == token.ADD {
			left, lok := ExtractMessage(v.X, pass)
			right, rok := ExtractMessage(v.Y, pass)

			if lok {
				return left, true
			}
			if rok {
				return right, true
			}

			return "", false
		}

	case *ast.CallExpr:
		if isFmtSprintf(pass, v) && len(v.Args) > 0 {
			if formatLit, ok := v.Args[0].(*ast.BasicLit); ok && formatLit.Kind == token.STRING {
				return checkers.UnquoteStringLiteral(formatLit)
			}
		}
	}

	return "", false
}

func isFmtSprintf(pass *analysis.Pass, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	obj := pass.TypesInfo.Uses[sel.Sel]
	if obj == nil {
		return false
	}
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	pkg := fn.Pkg()
	if pkg == nil {
		return false
	}
	return pkg.Path() == "fmt" && fn.Name() == "Sprintf"
}
