package rules

import (
	"go/ast"
	"strings"

	"github.com/alishashelby/log-linter/pkg/analyzer/checkers"
	"github.com/alishashelby/log-linter/pkg/analyzer/config"
	"github.com/alishashelby/log-linter/pkg/analyzer/diagnostic"
	"golang.org/x/tools/go/analysis"
)

func CheckSensitive(pass *analysis.Pass, call *ast.CallExpr, msg string, cfg config.Config) {
	lower := strings.ToLower(msg)
	if checkers.IsSensitive(lower, cfg.SensitiveKeywords) {
		diagnostic.Report(pass, call, errSensitiveData.Error())
		return
	}
}
