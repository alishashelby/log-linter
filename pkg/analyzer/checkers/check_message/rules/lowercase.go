package rules

import (
	"go/ast"
	"go/token"

	"github.com/alishashelby/log-linter/pkg/analyzer/diagnostic"
	"golang.org/x/tools/go/analysis"
)

func CheckLowercase(pass *analysis.Pass, call *ast.CallExpr, msg string, lit *ast.BasicLit) {
	if len(msg) == 0 {
		return
	}
	violates, fixed, fixable := lowercaseSuggestion(msg)
	if !violates {
		return
	}

	if lit != nil && lit.Kind == token.STRING && fixable {
		if fixes, ok := FixLowercase(lit, fixed); ok {
			diagnostic.ReportWithFixes(pass, call, errStartWithLowercaseOnly.Error(), fixes)
			return
		}
	}
	diagnostic.Report(pass, call, errStartWithLowercaseOnly.Error())
}
