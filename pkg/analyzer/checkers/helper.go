package checkers

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
)

func UnquoteStringLiteral(lit *ast.BasicLit) (string, bool) {
	if lit == nil || lit.Kind != token.STRING {
		return "", false
	}

	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return strings.Trim(lit.Value, `"`), true
	}

	return s, true
}
