package pii_lint

import (
	"os"
	"testing"

	"github.com/vphpersson/go_lint/pkg/pii"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		packageName string
	}{
		{name: "personal data in literals and comments is flagged", packageName: "flagged"},
		{name: "test data, templates and other numbers are not flagged", packageName: "clean"},
		{name: "generated files are not checked", packageName: "generated"},
		{name: "positions in files with CRLF line endings are found from the file", packageName: "crlf"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			analysistest.Run(t, analysistest.TestData(), Analyzer, testCase.packageName)
		})
	}
}

// TestPositions checks that each diagnostic spans exactly the personal data it reports, as written in the file, through escape sequences and carriage returns.
func TestPositions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		packageName string
	}{
		{name: "escapes, raw strings and comments", packageName: "flagged"},
		{name: "CRLF line endings", packageName: "crlf"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			for _, result := range analysistest.Run(t, analysistest.TestData(), Analyzer, testCase.packageName) {
				for _, diagnostic := range result.Diagnostics {
					start := result.Pass.Fset.Position(diagnostic.Pos)
					end := result.Pass.Fset.Position(diagnostic.End)
					content, err := os.ReadFile(start.Filename)
					if err != nil {
						t.Fatalf("read %s: %v", start.Filename, err)
					}

					spanned := string(content[start.Offset:end.Offset])
					matches := pii.Find(spanned)
					if len(matches) != 1 || matches[0].Start != 0 || matches[0].End != len(spanned) {
						t.Errorf("%s: diagnostic %q spans %q, which is not one whole match", start, diagnostic.Message, spanned)
					}
				}
			}
		})
	}
}

func TestDecode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		literal     string
		wantValue   string
		wantOffsets []int
		wantOK      bool
	}{
		{name: "plain", literal: `"ab"`, wantValue: "ab", wantOffsets: []int{1, 2, 3}, wantOK: true},
		{name: "escape", literal: `"a\nb"`, wantValue: "a\nb", wantOffsets: []int{1, 2, 4, 5}, wantOK: true},
		{name: "hexadecimal escape", literal: `"\x40b"`, wantValue: "@b", wantOffsets: []int{1, 5, 6}, wantOK: true},
		{name: "multibyte character", literal: `"åb"`, wantValue: "åb", wantOffsets: []int{1, 1, 3, 4}, wantOK: true},
		{name: "Unicode escape", literal: `"\u00e5b"`, wantValue: "åb", wantOffsets: []int{1, 1, 7, 8}, wantOK: true},
		{name: "raw", literal: "`a\\nb`", wantValue: `a\nb`, wantOffsets: []int{1, 2, 3, 4, 5}, wantOK: true},
		{name: "raw with carriage return", literal: "`a\r\nb`", wantValue: "a\nb", wantOffsets: []int{1, 3, 4, 5}, wantOK: true},
		{name: "empty", literal: `""`, wantValue: "", wantOffsets: []int{1}, wantOK: true},
		{name: "invalid escape", literal: `"\q"`, wantOK: false},
		{name: "too short", literal: `"`, wantOK: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			value, offsets, ok := decode(testCase.literal)
			if ok != testCase.wantOK {
				t.Fatalf("decode(%q) ok = %v, want %v", testCase.literal, ok, testCase.wantOK)
			}
			if !ok {
				return
			}
			if value != testCase.wantValue {
				t.Errorf("decode(%q) value = %q, want %q", testCase.literal, value, testCase.wantValue)
			}
			if len(offsets) != len(testCase.wantOffsets) {
				t.Fatalf("decode(%q) offsets = %v, want %v", testCase.literal, offsets, testCase.wantOffsets)
			}
			for i := range offsets {
				if offsets[i] != testCase.wantOffsets[i] {
					t.Errorf("decode(%q) offsets = %v, want %v", testCase.literal, offsets, testCase.wantOffsets)
					break
				}
			}
		})
	}
}
