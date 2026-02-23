package check_fields

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/alishashelby/log-linter/pkg/analyzer/checkers"
	"github.com/alishashelby/log-linter/pkg/analyzer/config"
	"github.com/alishashelby/log-linter/pkg/analyzer/diagnostic"
	"golang.org/x/tools/go/analysis"
)

func checkZapFields(pass *analysis.Pass, args []ast.Expr, funcName string, cfg config.Config) {
	if strings.HasSuffix(funcName, "w") {
		for i := 0; i < len(args); i++ {
			keyLit, ok := args[i].(*ast.BasicLit)
			if !ok {
				continue
			}
			key, ok := checkers.UnquoteStringLiteral(keyLit)
			if !ok {
				continue
			}
			if checkers.IsSensitive(key, cfg.SensitiveKeywords) {
				diagnostic.Report(pass, keyLit, errZapSensitiveData.Error())
			}
			i++
		}
		return
	}

	for _, arg := range args {

		fieldCall, ok := arg.(*ast.CallExpr)
		if !ok {
			continue
		}

		sel, ok := fieldCall.Fun.(*ast.SelectorExpr)
		if !ok {
			continue
		}

		obj := pass.TypesInfo.Uses[sel.Sel]
		if obj == nil {
			continue
		}

		fn, ok := obj.(*types.Func)
		if !ok {
			continue
		}

		pkg := fn.Pkg()
		if pkg == nil {
			continue
		}

		switch pkg.Path() {
		case "go.uber.org/zap":
			checkZapField(pass, fieldCall, cfg)
		}
	}
}

func checkZapField(pass *analysis.Pass, call *ast.CallExpr, cfg config.Config) {
	if len(call.Args) < 2 {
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
		diagnostic.Report(pass, call, errZapSensitiveData.Error())
	}
}
