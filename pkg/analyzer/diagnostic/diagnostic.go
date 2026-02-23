package diagnostic

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

func Report(pass *analysis.Pass, node ast.Node, message string) {
	pass.Report(analysis.Diagnostic{
		Pos:     node.Pos(),
		End:     node.End(),
		Message: message,
	})
}

func ReportWithFixes(pass *analysis.Pass, node ast.Node, message string, fixes []analysis.SuggestedFix) {
	pass.Report(analysis.Diagnostic{
		Pos:            node.Pos(),
		End:            node.End(),
		Message:        message,
		SuggestedFixes: fixes,
	})
}
