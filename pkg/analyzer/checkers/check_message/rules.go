package check_message

import (
	"go/ast"

	"github.com/alishashelby/log-linter/pkg/analyzer/checkers/check_message/rules"
	"github.com/alishashelby/log-linter/pkg/analyzer/config"
	"golang.org/x/tools/go/analysis"
)

func CheckMessageRules(pass *analysis.Pass, call *ast.CallExpr, msg string, cfg config.Config) {
	var lit *ast.BasicLit

	if len(call.Args) > 0 {
		if bl, ok := call.Args[0].(*ast.BasicLit); ok {
			lit = bl
		}
	}

	if cfg.EnableLowercase {
		rules.CheckLowercase(pass, call, msg, lit)
	}
	if cfg.EnableEnglishOnly {
		rules.CheckEnglish(pass, call, msg)
	}
	if cfg.EnableSpecialSymbols {
		rules.CheckSpecialSymbols(pass, call, msg, lit, cfg)
	}
	if cfg.EnableSensitive {
		rules.CheckSensitive(pass, call, msg, cfg)
	}
}
