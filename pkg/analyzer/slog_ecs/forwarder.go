package slog_ecs

import (
	"go/ast"
	"go/types"
)

// forwarder is a fact about a function that spreads its variadic parameter, whole and unchanged, into
// a logging call at the top level of a line, as utils_go's LogError does: the arguments it is called
// with are checked as the logging call's would be.
type forwarder struct {
	Arguments arguments
}

func (*forwarder) AFact() {}

func (f *forwarder) String() string {
	if f.Arguments == attributesOnly {
		return "forwards attributes to slog"
	}

	return "forwards keys and values to slog"
}

// candidate is a function of the package that may forward its variadic parameter to slog.
type candidate struct {
	function  *types.Func
	body      *ast.BlockStmt
	parameter *types.Var
	arguments arguments
}

// candidates returns the functions declared in the package whose variadic parameter is a []any or a
// []slog.Attr.
func (c *checker) candidates() []*candidate {
	var candidates []*candidate

	for _, file := range c.pass.Files {
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Body == nil {
				continue
			}

			object, ok := c.pass.TypesInfo.Defs[function.Name].(*types.Func)
			if !ok || !object.Signature().Variadic() {
				continue
			}

			parameters := object.Signature().Params()
			parameter := parameters.At(parameters.Len() - 1)

			slice, ok := parameter.Type().Underlying().(*types.Slice)
			if !ok {
				continue
			}

			var kind arguments
			switch element := slice.Elem(); {
			case isNamed(element, slogPath, "Attr"):
				kind = attributesOnly
			case types.IsInterface(element):
				// Only a []any spreads into slog's ...any.
				kind = keyValues
			default:
				continue
			}

			candidates = append(candidates, &candidate{function: object, body: function.Body, parameter: parameter, arguments: kind})
		}
	}

	return candidates
}

// forwards reports whether a candidate spreads its variadic parameter into a logging call as its
// attributes, while every other use keeps the caller's arguments as they were given and first: only
// appends after them, reads, and spreads into calls that leave them as they are.
func (c *checker) forwards(candidate *candidate) bool {
	if _, ok := c.usesOf(candidate.body, candidate.parameter); !ok {
		return false
	}

	found := false

	ast.Inspect(candidate.body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || found || !call.Ellipsis.IsValid() {
			return !found
		}

		// A parameter of the one kind can only be spread into a call taking the same.
		logCall := c.logCallOf(call)
		if logCall == nil || len(call.Args) != logCall.first+1 {
			return true
		}

		identifier := identifierOf(call.Args[logCall.first])
		found = identifier != nil && c.pass.TypesInfo.ObjectOf(identifier) == candidate.parameter

		return !found
	})

	return found
}

// exportForwarders exports a forwarder fact for each function of the package that forwards to slog,
// directly or through another such function.
func (c *checker) exportForwarders() {
	candidates := c.candidates()
	exported := make([]bool, len(candidates))

	for changed := true; changed; {
		changed = false

		for index, candidate := range candidates {
			if exported[index] || !c.forwards(candidate) {
				continue
			}

			c.pass.ExportObjectFact(candidate.function, &forwarder{Arguments: candidate.arguments})
			exported[index] = true
			changed = true
		}
	}
}
