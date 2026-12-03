// Command go_lint runs the analyzers on their own, for use outside golangci-lint.
package main

import (
	"github.com/vphpersson/go_lint/pkg/analyzer/fuzz_clip"
	"github.com/vphpersson/go_lint/pkg/analyzer/pii_lint"
	"github.com/vphpersson/go_lint/pkg/analyzer/slog_ecs"
	"github.com/vphpersson/go_lint/pkg/analyzer/struct_tag"
	"github.com/vphpersson/go_lint/pkg/analyzer/url_concat"
	"github.com/vphpersson/go_lint/pkg/analyzer/variadic_append"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/multichecker"
)

// analyzers are the analyzers the command runs: every one under pkg/analyzer, as the golangci-lint plugins serve them.
var analyzers = []*analysis.Analyzer{
	fuzz_clip.Analyzer,
	pii_lint.Analyzer,
	slog_ecs.Analyzer,
	struct_tag.Analyzer,
	url_concat.Analyzer,
	variadic_append.Analyzer,
}

func main() {
	multichecker.Main(analyzers...)
}
