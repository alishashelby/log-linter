package check_fields

import (
	"go/ast"

	"github.com/alishashelby/log-linter/pkg/analyzer/checkers"
	"github.com/alishashelby/log-linter/pkg/analyzer/config"
	"github.com/alishashelby/log-linter/pkg/analyzer/diagnostic"
	"golang.org/x/tools/go/analysis"
)

func checkSlogFields(pass *analysis.Pass, args []ast.Expr, cfg config.Config) {
	for i := 0; i < len(args); i++ {
		if fieldCall, ok := args[i].(*ast.CallExpr); ok {
			checkSlogField(pass, fieldCall, cfg)
			continue
		}

		keyLit, ok := args[i].(*ast.BasicLit)
		if !ok {
			continue
		}
		key, ok := checkers.UnquoteStringLiteral(keyLit)
		if !ok {
			continue
		}
		if checkers.IsSensitive(key, cfg.SensitiveKeywords) {
			diagnostic.Report(pass, keyLit, errSlogSensitiveData.Error())
		}
		i++
	}
}

func checkSlogField(pass *analysis.Pass, call *ast.CallExpr, cfg config.Config) {
	if len(call.Args) == 0 {
		return
	}

	keyLit, ok := call.Args[0].(*ast.BasicLit)
	if !ok {
		return
	}

	key, ok := checkers.UnquoteStringLiteral(keyLit)
	if !ok {
		return
	}
	if checkers.IsSensitive(key, cfg.SensitiveKeywords) {
		diagnostic.Report(pass, call, errSlogSensitiveData.Error())
	}
}
