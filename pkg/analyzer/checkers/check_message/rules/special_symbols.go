package rules

import (
	"go/ast"
	"go/token"

	"github.com/alishashelby/log-linter/pkg/analyzer/config"
	"github.com/alishashelby/log-linter/pkg/analyzer/diagnostic"
	"golang.org/x/tools/go/analysis"
)

func CheckSpecialSymbols(pass *analysis.Pass, call *ast.CallExpr, msg string, lit *ast.BasicLit, cfg config.Config) {
	violates, fixed, fixable := specialSymbolsSuggestion(msg, cfg.AllowedPunctuation)
	if !violates {
		return
	}

	if lit != nil && lit.Kind == token.STRING && fixable {
		if fixes, ok := FixSpecialSymbols(lit, fixed); ok {
			diagnostic.ReportWithFixes(pass, call, errNoSpecialSymbols.Error(), fixes)
			return
		}
	}

	diagnostic.Report(pass, call, errNoSpecialSymbols.Error())
}
