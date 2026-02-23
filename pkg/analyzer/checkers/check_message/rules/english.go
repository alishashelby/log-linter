package rules

import (
	"go/ast"
	"unicode"

	"github.com/alishashelby/log-linter/pkg/analyzer/diagnostic"
	"golang.org/x/tools/go/analysis"
)

func CheckEnglish(pass *analysis.Pass, call *ast.CallExpr, msg string) {
	for _, r := range msg {
		if unicode.IsLetter(r) && !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			diagnostic.Report(pass, call, errInEnglishOnly.Error())
			return
		}
	}
}
