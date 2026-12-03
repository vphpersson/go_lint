package slog_ecs_test

import (
	"testing"

	"github.com/vphpersson/go_lint/pkg/analyzer/slog_ecs"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		packageName string
	}{
		{name: "plain values under ECS objects and slog's own keys are flagged", packageName: "flagged"},
		{name: "groups, dotted keys, objects, unknown values and grouped loggers are not flagged", packageName: "clean"},
		{name: "a logger's own attributes within a group are not flagged", packageName: "logger"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			analysistest.Run(t, analysistest.TestData(), slog_ecs.Analyzer, testCase.packageName)
		})
	}
}
