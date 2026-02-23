package rules

import (
	"go/ast"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

func quoteLikeOriginal(oldLitValue string, newContent string) string {
	if strings.HasPrefix(oldLitValue, "`") && strings.HasSuffix(oldLitValue, "`") {
		if !strings.ContainsRune(newContent, '`') {
			return "`" + newContent + "`"
		}
	}

	return strconv.Quote(newContent)
}

func lowercaseSuggestion(msg string) (violates bool, fixed string, fixable bool) {
	if msg == "" {
		return false, "", false
	}

	r := []rune(msg)
	if len(r) == 0 {
		return false, "", false
	}

	if !unicode.IsLetter(r[0]) {
		return true, "", false
	}

	if unicode.IsLower(r[0]) {
		return false, "", false
	}

	if unicode.IsUpper(r[0]) {
		r[0] = unicode.ToLower(r[0])
		return true, string(r), true
	}

	return true, "", false
}

func FixLowercase(lit *ast.BasicLit, newContent string) ([]analysis.SuggestedFix, bool) {
	if lit == nil || newContent == "" {
		return nil, false
	}
	newLit := quoteLikeOriginal(lit.Value, newContent)
	if newLit == lit.Value {
		return nil, false
	}

	return []analysis.SuggestedFix{
		{
			Message: "make log message start with lowercase",
			TextEdits: []analysis.TextEdit{
				{Pos: lit.Pos(), End: lit.End(), NewText: []byte(newLit)},
			},
		},
	}, true
}

func specialSymbolsSuggestion(msg string, allowedPunctuation string) (violates bool, fixed string, fixable bool) {
	if msg == "" {
		return false, "", false
	}

	var b strings.Builder
	b.Grow(len(msg))
	for _, r := range msg {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || strings.ContainsRune(allowedPunctuation, r) {
			b.WriteRune(r)
			continue
		}
		violates = true
	}

	if !violates {
		return false, "", false
	}
	fixed = strings.TrimSpace(b.String())

	return true, fixed, fixed != msg
}

func FixSpecialSymbols(lit *ast.BasicLit, newContent string) ([]analysis.SuggestedFix, bool) {
	if lit == nil || newContent == "" {
		return nil, false
	}

	newLit := quoteLikeOriginal(lit.Value, newContent)
	if newLit == lit.Value {
		return nil, false
	}

	return []analysis.SuggestedFix{
		{
			Message: "remove special symbols/emoji from log message",
			TextEdits: []analysis.TextEdit{
				{Pos: lit.Pos(), End: lit.End(), NewText: []byte(newLit)},
			},
		},
	}, true
}
