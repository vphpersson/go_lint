package gclplugin

import (
	"os"
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"github.com/vphpersson/go_lint/pkg/analyzer/fuzz_clip"
	"github.com/vphpersson/go_lint/pkg/analyzer/pii_lint"
	"github.com/vphpersson/go_lint/pkg/analyzer/slog_ecs"
	"github.com/vphpersson/go_lint/pkg/analyzer/struct_tag"
	"github.com/vphpersson/go_lint/pkg/analyzer/url_concat"
	"github.com/vphpersson/go_lint/pkg/analyzer/variadic_append"
	"golang.org/x/tools/go/analysis"
)

// pluginTestCases are the plugins golangci-lint is to find, each with the analyzer it serves and the load mode that analyzer needs.
var pluginTestCases = []struct {
	name     string
	analyzer *analysis.Analyzer
	loadMode string
}{
	{name: "fuzzclip", analyzer: fuzz_clip.Analyzer, loadMode: register.LoadModeTypesInfo},
	{name: "piilint", analyzer: pii_lint.Analyzer, loadMode: register.LoadModeSyntax},
	{name: "slogecs", analyzer: slog_ecs.Analyzer, loadMode: register.LoadModeTypesInfo},
	{name: "structtaglint", analyzer: struct_tag.Analyzer, loadMode: register.LoadModeSyntax},
	{name: "urlconcat", analyzer: url_concat.Analyzer, loadMode: register.LoadModeTypesInfo},
	{name: "variadicappend", analyzer: variadic_append.Analyzer, loadMode: register.LoadModeTypesInfo},
}

func TestPlugins(t *testing.T) {
	t.Parallel()

	for _, testCase := range pluginTestCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			newPlugin, err := register.GetPlugin(testCase.name)
			if err != nil {
				t.Fatalf("plugin %q is not registered: %v", testCase.name, err)
			}

			// No analyzer takes settings, so whatever a configuration gives is ignored.
			for _, settings := range []any{nil, map[string]any{"unknown": true}} {
				plugin, err := newPlugin(settings)
				if err != nil {
					t.Fatalf("new plugin with settings %v: %v", settings, err)
				}

				analyzers, err := plugin.BuildAnalyzers()
				if err != nil {
					t.Fatalf("build analyzers: %v", err)
				}
				if len(analyzers) != 1 || analyzers[0] != testCase.analyzer {
					t.Errorf("plugin builds %v, want only %s", analyzers, testCase.analyzer.Name)
				}
				if mode := plugin.GetLoadMode(); mode != testCase.loadMode {
					t.Errorf("load mode = %q, want %q", mode, testCase.loadMode)
				}
			}

			// The plugin is named after its analyzer, so that one name enables it in golangci-lint and selects it in the go_lint command.
			if testCase.analyzer.Name != testCase.name {
				t.Errorf("analyzer is named %q, want it named after its plugin, %q", testCase.analyzer.Name, testCase.name)
			}
		})
	}
}

// TestEveryAnalyzerIsAPlugin checks that each analyzer package has a plugin, so that a new analyzer is not left out of golangci-lint.
func TestEveryAnalyzerIsAPlugin(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir("../pkg/analyzer")
	if err != nil {
		t.Fatalf("read the analyzer packages: %v", err)
	}

	var packages []string
	for _, entry := range entries {
		if entry.IsDir() {
			packages = append(packages, entry.Name())
		}
	}

	if len(packages) != len(pluginTestCases) {
		t.Errorf("pkg/analyzer has %d packages, %v, but %d plugins are expected; register the new analyzer and add it here", len(packages), packages, len(pluginTestCases))
	}
}
