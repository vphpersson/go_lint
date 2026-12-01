package fuzz_clip_test

import (
	"testing"

	"github.com/vphpersson/go_lint/pkg/analyzer/fuzz_clip"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		packageName string
	}{
		{name: "fuzz inputs used before a clip are flagged", packageName: "flagged"},
		{name: "clipped inputs, other inputs and other functions are not flagged", packageName: "clean"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			analysistest.Run(t, analysistest.TestData(), fuzz_clip.Analyzer, testCase.packageName)
		})
	}
}
