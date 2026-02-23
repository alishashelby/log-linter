package analyzer

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAll(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	testdata := filepath.Join(filepath.Dir(filepath.Dir(wd)), "testdata")

	analysistest.Run(t, testdata, Analyzer, "rules")
}
