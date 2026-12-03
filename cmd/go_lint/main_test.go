//nolint:piilint // The fixture holds one finding for each analyzer, piilint's included.
package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/golangci/plugin-module-register/register"
	_ "github.com/vphpersson/go_lint/gclplugin"
	"golang.org/x/tools/go/analysis"
)

func TestAnalyzers(t *testing.T) {
	t.Parallel()

	if err := analysis.Validate(analyzers); err != nil {
		t.Fatalf("the analyzers are not valid together: %v", err)
	}

	entries, err := os.ReadDir("../../pkg/analyzer")
	if err != nil {
		t.Fatalf("read the analyzer packages: %v", err)
	}
	packageCount := 0
	for _, entry := range entries {
		if entry.IsDir() {
			packageCount++
		}
	}
	if packageCount != len(analyzers) {
		t.Errorf("pkg/analyzer has %d packages but the command runs %d analyzers", packageCount, len(analyzers))
	}

	for _, analyzer := range analyzers {
		t.Run(analyzer.Name, func(t *testing.T) {
			t.Parallel()

			newPlugin, err := register.GetPlugin(analyzer.Name)
			if err != nil {
				t.Fatalf("no golangci-lint plugin serves the command's analyzer %q: %v", analyzer.Name, err)
			}
			plugin, err := newPlugin(nil)
			if err != nil {
				t.Fatalf("new plugin: %v", err)
			}
			served, err := plugin.BuildAnalyzers()
			if err != nil {
				t.Fatalf("build analyzers: %v", err)
			}
			if !slices.Contains(served, analyzer) {
				t.Errorf("plugin %q serves %v, not the command's analyzer", analyzer.Name, served)
			}
		})
	}
}

// fixture is a package with one finding for each analyzer. The address is made up.
const fixture = `package fixture

import "log/slog"

type user struct {
	Email string ` + "`" + `json:"omitempty"` + "`" + `
}

const contact = "firstname.lastname@company.se"

func endpoint(host string) string {
	return "https://" + host + "/v1"
}

func extend(values ...int) []int {
	return append(values, 1)
}

func logUser(name string) {
	slog.Info("Logged in.", "user", name)
}
`

const cleanFixture = `package fixture

const contact = "name@example.com"
`

// The messages each analyzer reports for the fixture.
const (
	piiMessage            = "email address in string literal"
	slogECSMessage        = `"user" is an ECS object`
	structTagMessage      = `json tag name "omitempty" is an option word`
	urlConcatMessage      = "URL built by string concatenation"
	variadicAppendMessage = `append to variadic parameter "values"`
)

// TestCommand builds the command and runs it on a module of its own, so that what is tested is the program as it is run: its analyzers, its flags and its exit status.
func TestCommand(t *testing.T) {
	t.Parallel()

	binary := filepath.Join(t.TempDir(), "go_lint")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the command: %v\n%s", err, output)
	}

	testCases := []struct {
		name       string
		source     string
		arguments  []string
		wantStatus int
		want       []string
		wantAbsent []string
	}{
		{
			name:       "every analyzer runs by default",
			source:     fixture,
			wantStatus: 3,
			want:       []string{piiMessage, slogECSMessage, structTagMessage, urlConcatMessage, variadicAppendMessage},
		},
		{
			name:       "a flag selects one analyzer",
			source:     fixture,
			arguments:  []string{"-piilint"},
			wantStatus: 3,
			want:       []string{piiMessage},
			wantAbsent: []string{slogECSMessage, structTagMessage, urlConcatMessage, variadicAppendMessage},
		},
		{
			name:       "a clean package passes",
			source:     cleanFixture,
			wantStatus: 0,
			wantAbsent: []string{piiMessage},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			module := t.TempDir()
			files := map[string]string{
				"go.mod":     "module example.com/fixture\n\ngo 1.27\n",
				"fixture.go": testCase.source,
			}
			for name, content := range files {
				if err := os.WriteFile(filepath.Join(module, name), []byte(content), 0o600); err != nil {
					t.Fatalf("write %s: %v", name, err)
				}
			}

			run := exec.CommandContext(t.Context(), binary, append(testCase.arguments, "./...")...) //nolint:gosec // The command built above, on arguments from the table.
			run.Dir = module
			run.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
			output, err := run.CombinedOutput()

			status := 0
			if exitError, ok := errors.AsType[*exec.ExitError](err); ok {
				status = exitError.ExitCode()
			} else if err != nil {
				t.Fatalf("run the command: %v", err)
			}
			if status != testCase.wantStatus {
				t.Errorf("exit status = %d, want %d\n%s", status, testCase.wantStatus, output)
			}

			for _, message := range testCase.want {
				if !strings.Contains(string(output), message) {
					t.Errorf("output lacks %q\n%s", message, output)
				}
			}
			for _, message := range testCase.wantAbsent {
				if strings.Contains(string(output), message) {
					t.Errorf("output has %q\n%s", message, output)
				}
			}
		})
	}
}
