package detect_log

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

type Metadata struct {
	Package    string
	FuncName   string
	MessageInd int
	FieldsInd  int
}

func DetectLog(pass *analysis.Pass, call *ast.CallExpr) (Metadata, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return Metadata{}, false
	}

	obj := pass.TypesInfo.Uses[sel.Sel]
	if obj == nil {
		return Metadata{}, false
	}

	fn, ok := obj.(*types.Func)
	if !ok {
		return Metadata{}, false
	}

	pkg := fn.Pkg()
	if pkg == nil {
		return Metadata{}, false
	}

	path := pkg.Path()
	name := fn.Name()

	switch path {
	case "go.uber.org/zap":
		return Metadata{
			Package:    path,
			FuncName:   name,
			MessageInd: 0,
			FieldsInd:  1,
		}, true

	case "log/slog":
		if ind, ok := getSlogMessageIndex(name); ok {
			return Metadata{
				Package:    path,
				FuncName:   name,
				MessageInd: ind,
				FieldsInd:  ind + 1,
			}, true
		}

		return Metadata{}, false
	}

	return Metadata{}, false
}

func getSlogMessageIndex(name string) (int, bool) {
	switch name {
	case "Debug", "Info", "Warn", "Error":
		return 0, true
	case "DebugContext", "InfoContext", "WarnContext", "ErrorContext":
		return 1, true
	case "Log", "LogAttrs":
		return 2, true
	default:
		return 0, false
	}
}
