// Package pii_lint reports personal data in string literals and comments: email addresses, Swedish personal identity, coordination and phone numbers, IBANs and payment card numbers. Data about a real person does not belong in source code, where every clone, backup and build context carries it; tests and examples should use the values set aside for them, which are not reported. Test files are checked like any other, since a test is where a real number is most often pasted; generated files are not.
package pii_lint

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/vphpersson/go_lint/pkg/pii"
	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "piilint",
	Doc:  "Reports personal data (email addresses, Swedish personal identity, coordination and phone numbers, IBANs and payment card numbers) in string literals and comments.",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}

		source := readSource(pass, file)

		for _, group := range file.Comments {
			for _, comment := range group.List {
				text := comment.Text
				if strings.HasPrefix(text, "/*") {
					text = source.raw(comment.Slash, "/*", "*/", text)
				}
				report(pass, comment.Slash, text, nil, "comment")
			}
		}

		ast.Inspect(file, func(node ast.Node) bool {
			if literal, ok := node.(*ast.BasicLit); ok && literal.Kind == token.STRING {
				reportLiteral(pass, source, literal)
			}
			return true
		})
	}

	return nil, nil
}

// source is a Go file as it is written. The parser takes the carriage returns out of raw string literals and block comments, so in a file with CRLF line endings, the positions within them can only be found from the file itself.
type source struct {
	file    *token.File
	content string
}

// readSource reads the file an AST was parsed from. Its content is empty if the file cannot be read.
func readSource(pass *analysis.Pass, file *ast.File) *source {
	tokenFile := pass.Fset.File(file.FileStart)
	if tokenFile == nil || pass.ReadFile == nil {
		return &source{}
	}
	content, err := pass.ReadFile(tokenFile.Name())
	if err != nil {
		return &source{}
	}
	return &source{file: tokenFile, content: string(content)}
}

// raw returns the raw string literal or block comment at pos as it is written, carriage returns and all, given its delimiters and its text as parsed. It returns the parsed text if the file does not hold it.
func (s *source) raw(pos token.Pos, opening, closing, parsed string) string {
	if s.file == nil {
		return parsed
	}
	start := s.file.Offset(pos)
	if start+len(opening) > len(s.content) {
		return parsed
	}
	length := strings.Index(s.content[start+len(opening):], closing)
	if length < 0 {
		return parsed
	}
	written := s.content[start : start+len(opening)+length+len(closing)]
	if strings.ReplaceAll(written, "\r", "") != parsed {
		return parsed
	}
	return written
}

// reportLiteral reports the personal data in the value of a string literal, at its place in the source. A literal that cannot be decoded is searched as it is written.
func reportLiteral(pass *analysis.Pass, source *source, literal *ast.BasicLit) {
	written := literal.Value
	if strings.HasPrefix(written, "`") {
		written = source.raw(literal.ValuePos, "`", "`", written)
	}

	value, offsets, ok := decode(written)
	if !ok {
		report(pass, literal.Pos(), written, nil, "string literal")
		return
	}
	report(pass, literal.Pos(), value, offsets, "string literal")
}

// report reports the personal data in text, which starts at pos in the source. offsets maps each byte of the text to its offset in the source, with one more entry for the end; nil maps each byte to itself.
func report(pass *analysis.Pass, pos token.Pos, text string, offsets []int, where string) {
	sourceOffset := func(i int) int {
		if offsets == nil {
			return i
		}
		return offsets[i]
	}

	for _, match := range pii.Find(text) {
		pass.Report(analysis.Diagnostic{
			Pos:     pos + token.Pos(sourceOffset(match.Start)),
			End:     pos + token.Pos(sourceOffset(match.End)),
			Message: match.Kind.String() + " in " + where + "; " + match.Kind.Advice(),
		})
	}
}

// decode returns the value of a string literal, with the offset in the literal at which each byte of the value is written and one more entry for the closing quote. The bytes of an escape sequence all map to its backslash.
func decode(literal string) (string, []int, bool) {
	if len(literal) < 2 {
		return "", nil, false
	}

	body := literal[1 : len(literal)-1]
	value := make([]byte, 0, len(body))
	offsets := make([]int, 0, len(body)+1)

	if literal[0] == '`' {
		for i := range len(body) {
			// A raw string's value leaves out the carriage returns written in it.
			if body[i] == '\r' {
				continue
			}
			value = append(value, body[i])
			offsets = append(offsets, 1+i)
		}
	} else {
		for rest := body; len(rest) > 0; {
			offset := 1 + len(body) - len(rest)
			character, multibyte, tail, err := strconv.UnquoteChar(rest, '"')
			if err != nil {
				return "", nil, false
			}

			length := len(value)
			if multibyte {
				value = utf8.AppendRune(value, character)
			} else {
				value = append(value, byte(character)) //nolint:gosec // Without multibyte, UnquoteChar returns a byte value.
			}
			for range len(value) - length {
				offsets = append(offsets, offset)
			}
			rest = tail
		}
	}

	return string(value), append(offsets, len(literal)-1), true
}
