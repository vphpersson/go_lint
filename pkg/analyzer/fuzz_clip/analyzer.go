// Package fuzz_clip reports a fuzz target that uses a []byte input before clipping its capacity to its
// length. The fuzzer hands a target a slice with spare capacity behind it, and a slice expression is
// checked against the capacity, not the length, so a parser that reads a few bytes past the end gets
// the fuzzer's stale bytes instead of a panic, and the fuzzer never sees the bug. Clipping the input
// as the target's first use of it, data = data[:len(data):len(data)] or data = slices.Clip(data),
// makes that read panic.
package fuzz_clip

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const fuzzMethodName = "(*testing.F).Fuzz"

var Analyzer = &analysis.Analyzer{
	Name: "fuzzclip",
	Doc:  "Reports a fuzz target that uses a []byte input before clipping its capacity to its length, which hides reads past its end from the fuzzer.",
	Run:  run,
}

// isByteSlice reports whether a type is a slice of bytes, the one fuzz input with a capacity.
func isByteSlice(typ types.Type) bool {
	slice, ok := typ.Underlying().(*types.Slice)
	if !ok {
		return false
	}

	basic, ok := slice.Elem().Underlying().(*types.Basic)

	return ok && basic.Kind() == types.Uint8
}

// refersTo reports whether an expression is an identifier resolving to the object.
func refersTo(typesInfo *types.Info, expression ast.Expr, object types.Object) bool {
	identifier, ok := ast.Unparen(expression).(*ast.Ident)

	return ok && typesInfo.Uses[identifier] == object
}

// isLengthOf reports whether an expression is the builtin len applied to the object.
func isLengthOf(typesInfo *types.Info, expression ast.Expr, object types.Object) bool {
	call, ok := ast.Unparen(expression).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}

	builtin, ok := typeutil.Callee(typesInfo, call).(*types.Builtin)

	return ok && builtin.Name() == "len" && refersTo(typesInfo, call.Args[0], object)
}

// isZero reports whether an expression is absent or the constant zero, as the low bound of a slice
// expression that starts at the beginning.
func isZero(typesInfo *types.Info, expression ast.Expr) bool {
	if expression == nil {
		return true
	}

	value := typesInfo.Types[expression].Value

	return value != nil && constant.Sign(value) == 0
}

// clipsTo reports whether an expression is the object clipped to its length: object[:len(object):len(object)]
// or slices.Clip(object).
func clipsTo(typesInfo *types.Info, expression ast.Expr, object types.Object) bool {
	switch typed := ast.Unparen(expression).(type) {
	case *ast.SliceExpr:
		// A slice with two indices has no Max, which rules it out: it keeps the capacity it had.
		return refersTo(typesInfo, typed.X, object) &&
			isZero(typesInfo, typed.Low) &&
			isLengthOf(typesInfo, typed.High, object) &&
			isLengthOf(typesInfo, typed.Max, object)
	case *ast.CallExpr:
		function, ok := typeutil.Callee(typesInfo, typed).(*types.Func)
		if !ok || function.Pkg() == nil || function.Pkg().Path() != "slices" || function.Name() != "Clip" {
			return false
		}

		return len(typed.Args) == 1 && refersTo(typesInfo, typed.Args[0], object)
	default:
		return false
	}
}

// isClip reports whether a statement assigns the object its own clipped value.
func isClip(typesInfo *types.Info, statement ast.Stmt, object types.Object) bool {
	assignment, ok := statement.(*ast.AssignStmt)
	if !ok || assignment.Tok != token.ASSIGN || len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 {
		return false
	}

	return refersTo(typesInfo, assignment.Lhs[0], object) && clipsTo(typesInfo, assignment.Rhs[0], object)
}

// firstUse returns the first identifier in a node that resolves to the object, or nil.
func firstUse(typesInfo *types.Info, node ast.Node, object types.Object) *ast.Ident {
	var found *ast.Ident

	ast.Inspect(node, func(child ast.Node) bool {
		if found != nil {
			return false
		}

		if identifier, ok := child.(*ast.Ident); ok && typesInfo.Uses[identifier] == object {
			found = identifier
		}

		return true
	})

	return found
}

// callback returns the body and signature of the function a fuzz target is given, when it is a
// function literal or a function declared in the package; anything else cannot be seen into.
func callback(typesInfo *types.Info, argument ast.Expr, declarations map[types.Object]*ast.FuncDecl) (*ast.BlockStmt, *types.Signature) {
	switch typed := ast.Unparen(argument).(type) {
	case *ast.FuncLit:
		signature, _ := typesInfo.TypeOf(typed).(*types.Signature)

		return typed.Body, signature
	case *ast.Ident, *ast.SelectorExpr:
		var identifier *ast.Ident
		if selector, ok := typed.(*ast.SelectorExpr); ok {
			identifier = selector.Sel
		} else {
			identifier, _ = typed.(*ast.Ident)
		}

		declaration := declarations[typesInfo.Uses[identifier]]
		if declaration == nil || declaration.Body == nil {
			return nil, nil
		}

		function, _ := typesInfo.Defs[declaration.Name].(*types.Func)
		if function == nil {
			return nil, nil
		}

		signature, _ := function.Type().(*types.Signature)

		return declaration.Body, signature
	default:
		return nil, nil
	}
}

// check reports each []byte input that a fuzz target's body uses before a top-level statement clips it.
func check(pass *analysis.Pass, body *ast.BlockStmt, signature *types.Signature) {
	parameters := signature.Params()

	// The first parameter is the *testing.T; the inputs follow it.
	for index := 1; index < parameters.Len(); index++ {
		parameter := parameters.At(index)
		if !isByteSlice(parameter.Type()) || parameter.Name() == "" || parameter.Name() == "_" {
			continue
		}

		for _, statement := range body.List {
			if isClip(pass.TypesInfo, statement, parameter) {
				break
			}

			if use := firstUse(pass.TypesInfo, statement, parameter); use != nil {
				pass.Reportf(
					use.Pos(),
					"fuzz input %q is used before its capacity is clipped, so a read past its end returns the fuzzer's spare bytes instead of panicking; begin the target with %s = %s[:len(%s):len(%s)]",
					parameter.Name(),
					parameter.Name(),
					parameter.Name(),
					parameter.Name(),
					parameter.Name(),
				)

				break
			}
		}
	}
}

func run(pass *analysis.Pass) (any, error) {
	typesInfo := pass.TypesInfo
	if typesInfo == nil {
		return nil, nil
	}

	// A target may be given a function declared elsewhere in the package rather than a literal.
	declarations := make(map[types.Object]*ast.FuncDecl)
	for _, file := range pass.Files {
		for _, declaration := range file.Decls {
			if function, ok := declaration.(*ast.FuncDecl); ok && function.Name != nil {
				if object := typesInfo.Defs[function.Name]; object != nil {
					declarations[object] = function
				}
			}
		}
	}

	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}

			function, ok := typeutil.Callee(typesInfo, call).(*types.Func)
			if !ok || function.FullName() != fuzzMethodName {
				return true
			}

			if body, signature := callback(typesInfo, call.Args[0], declarations); body != nil && signature != nil {
				check(pass, body, signature)
			}

			return true
		})
	}

	return nil, nil
}
