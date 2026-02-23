package check_message

import (
	"go/ast"
	"testing"

	"github.com/alishashelby/log-linter/pkg/analyzer/checkers/check_message/rules"
	"github.com/alishashelby/log-linter/pkg/analyzer/config"
	"golang.org/x/tools/go/analysis"
)

func newTestPass(out *[]string) *analysis.Pass {
	return &analysis.Pass{
		Report: func(d analysis.Diagnostic) {
			*out = append(*out, d.Message)
		},
	}
}

func testCallExpr() *ast.CallExpr {
	return &ast.CallExpr{
		Fun:    &ast.Ident{Name: "f", NamePos: 1},
		Lparen: 2,
		Rparen: 3,
	}
}

func assert(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("expected %d diagnostics, got %d: %#v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("diagnostic[%d]: expected %q, got %q (all=%#v)", i, want[i], got[i], got)
		}
	}
}

func TestCheckLowercase(t *testing.T) {
	call := testCallExpr()

	cases := []struct {
		name    string
		message string
		want    []string
	}{
		{
			name:    "empty_ok",
			message: "",
			want:    nil,
		},
		{
			name:    "non_letter_first_reports",
			message: "1start",
			want:    []string{"log message must start with a lowercase letter"},
		},
		{
			name:    "uppercase_first_reports",
			message: "Server started",
			want:    []string{"log message must start with a lowercase letter"},
		},
		{
			name:    "lowercase_first_ok",
			message: "server started",
			want:    nil,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var messages []string
			rules.CheckLowercase(newTestPass(&messages), call, tt.message, nil)
			assert(t, messages, tt.want...)
		})
	}
}

func TestCheckEnglish(t *testing.T) {
	call := testCallExpr()

	cases := []struct {
		name    string
		message string
		want    []string
	}{
		{
			name:    "ascii_ok",
			message: "hello world 123",
			want:    nil,
		},
		{
			name:    "cyrillic_reports",
			message: "привет",
			want:    []string{"log message must be in english only"},
		},
		{
			name:    "cjk_reports",
			message: "hello 世界",
			want:    []string{"log message must be in english only"},
		},
		{
			name:    "digits_only_ok",
			message: "12345",
			want:    nil,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var messages []string
			rules.CheckEnglish(newTestPass(&messages), call, tt.message)
			assert(t, messages, tt.want...)
		})
	}
}

func TestCheckSpecialSymbols(t *testing.T) {
	call := testCallExpr()

	cases := []struct {
		name    string
		message string
		want    []string
	}{
		{
			name:    "letters_digits_spaces_ok",
			message: "server started 2026",
			want:    nil,
		},
		{
			name:    "punctuation_reports",
			message: "server started!",
			want:    []string{"log message must not contain special characters or emoji"},
		},
		{
			name:    "tab_reports",
			message: "a\tb",
			want:    []string{"log message must not contain special characters or emoji"},
		},
		{
			name:    "emoji_reports",
			message: "hi 🚀",
			want:    []string{"log message must not contain special characters or emoji"},
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var messages []string
			rules.CheckSpecialSymbols(newTestPass(&messages), call, tt.message, nil, config.NewConfig())
			assert(t, messages, tt.want...)
		})
	}
}

func TestCheckSensitive(t *testing.T) {
	call := testCallExpr()

	cases := []struct {
		name    string
		message string
		want    []string
	}{
		{
			name:    "keyword_reports",
			message: "token expired",
			want:    []string{"log message may contain sensitive data"},
		},
		{
			name:    "case_insensitive_reports",
			message: "Password changed",
			want:    []string{"log message may contain sensitive data"},
		},
		{
			name:    "substring_ok",
			message: "tokenized value",
			want:    nil,
		},
		{
			name:    "no_keyword_ok",
			message: "user authenticated successfully",
			want:    nil,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var messages []string
			rules.CheckSensitive(newTestPass(&messages), call, tt.message, config.NewConfig())
			assert(t, messages, tt.want...)
		})
	}
}
