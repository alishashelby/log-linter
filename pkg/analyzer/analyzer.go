package analyzer

import (
	"go/ast"

	"github.com/alishashelby/log-linter/pkg/analyzer/checkers/check_fields"
	"github.com/alishashelby/log-linter/pkg/analyzer/checkers/check_message"
	"github.com/alishashelby/log-linter/pkg/analyzer/config"
	"github.com/alishashelby/log-linter/pkg/analyzer/detect_log"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = NewAnalyzer(config.NewConfig())

func NewAnalyzer(cfg config.Config) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "loglint",
		Doc:  "Checks that log messages' compliance with established rules",
		Run: func(pass *analysis.Pass) (interface{}, error) {
			return run(pass, cfg)
		},
		Requires: []*analysis.Analyzer{
			inspect.Analyzer,
		},
	}
}

func run(pass *analysis.Pass, cfg config.Config) (interface{}, error) {
	inspector := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	inspector.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		info, ok := detect_log.DetectLog(pass, call)
		if !ok {
			return
		}

		if info.MessageInd < 0 || info.MessageInd >= len(call.Args) {
			return
		}

		msg, ok := check_message.ExtractMessage(call.Args[info.MessageInd], pass)
		if ok {
			check_message.CheckMessageRules(pass, call, msg, cfg)
		}

		check_fields.CheckFields(pass, call, info, cfg)
	})

	return nil, nil
}
