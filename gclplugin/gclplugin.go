// Package gclplugin registers the analyzers as golangci-lint module plugins. They are registered
// separately, each under its own name, so that a configuration may enable one without the other.
package gclplugin

import (
	"github.com/golangci/plugin-module-register/register"
	"github.com/vphpersson/go_lint/pkg/analyzer/fuzz_clip"
	"github.com/vphpersson/go_lint/pkg/analyzer/pii_lint"
	"github.com/vphpersson/go_lint/pkg/analyzer/slog_ecs"
	"github.com/vphpersson/go_lint/pkg/analyzer/struct_tag"
	"github.com/vphpersson/go_lint/pkg/analyzer/url_concat"
	"github.com/vphpersson/go_lint/pkg/analyzer/variadic_append"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("fuzzclip", newFuzzClipPlugin)
	register.Plugin("piilint", newPIIPlugin)
	register.Plugin("slogecs", newSlogECSPlugin)
	register.Plugin("structtaglint", newStructTagPlugin)
	register.Plugin("urlconcat", newURLConcatPlugin)
	register.Plugin("variadicappend", newVariadicAppendPlugin)
}

// plugin serves any of the analyzers: what a plugin does is decided by the analyzer it is built
// with, and none of them needs settings of its own.
type plugin struct {
	analyzer *analysis.Analyzer
	loadMode string
}

func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{p.analyzer}, nil
}

func (p *plugin) GetLoadMode() string {
	return p.loadMode
}

// newFuzzClipPlugin asks for type information: testing.F's Fuzz, the len builtin and slices.Clip are recognized by their objects, and an input by the parameter it resolves to.
func newFuzzClipPlugin(_ any) (register.LinterPlugin, error) {
	return &plugin{analyzer: fuzz_clip.Analyzer, loadMode: register.LoadModeTypesInfo}, nil
}

// newPIIPlugin needs only the syntax: it reads string literals and comments.
func newPIIPlugin(_ any) (register.LinterPlugin, error) {
	return &plugin{analyzer: pii_lint.Analyzer, loadMode: register.LoadModeSyntax}, nil
}

// newSlogECSPlugin asks for type information: slog's functions and methods are recognized by their
// objects, keys are folded constants, and a value's JSON shape is told from its type.
func newSlogECSPlugin(_ any) (register.LinterPlugin, error) {
	return &plugin{analyzer: slog_ecs.Analyzer, loadMode: register.LoadModeTypesInfo}, nil
}

func newStructTagPlugin(_ any) (register.LinterPlugin, error) {
	return &plugin{analyzer: struct_tag.Analyzer, loadMode: register.LoadModeSyntax}, nil
}

// newVariadicAppendPlugin asks for type information: an identifier is matched against the parameter
// object it resolves to, rather than against a name.
func newVariadicAppendPlugin(_ any) (register.LinterPlugin, error) {
	return &plugin{analyzer: variadic_append.Analyzer, loadMode: register.LoadModeTypesInfo}, nil
}

// newURLConcatPlugin asks for type information: constants are folded, and the url.URL type and the URL-taking functions are recognized by their objects.
func newURLConcatPlugin(_ any) (register.LinterPlugin, error) {
	return &plugin{analyzer: url_concat.Analyzer, loadMode: register.LoadModeTypesInfo}, nil
}
