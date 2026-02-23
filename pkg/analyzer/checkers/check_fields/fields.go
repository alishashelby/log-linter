package check_fields

import (
	"go/ast"

	"github.com/alishashelby/log-linter/pkg/analyzer/config"
	"github.com/alishashelby/log-linter/pkg/analyzer/detect_log"
	"golang.org/x/tools/go/analysis"
)

func CheckFields(pass *analysis.Pass, call *ast.CallExpr, info detect_log.Metadata, cfg config.Config) {
	if info.FieldsInd < 0 || info.FieldsInd >= len(call.Args) {
		return
	}

	switch info.Package {
	case "go.uber.org/zap":
		checkZapFields(pass, call.Args[info.FieldsInd:], info.FuncName, cfg)
	case "log/slog":
		checkSlogFields(pass, call.Args[info.FieldsInd:], cfg)
	}
}
