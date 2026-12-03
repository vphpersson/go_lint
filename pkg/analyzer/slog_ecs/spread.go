package slog_ecs

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/types/typeutil"
)

// isBuiltin reports whether a call calls the builtin of the name.
func (c *checker) isBuiltin(call *ast.CallExpr, name string) bool {
	builtin, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Builtin)

	return ok && builtin.Name() == name
}

// identifierOf returns the expression as an identifier, or nil.
func identifierOf(expression ast.Expr) *ast.Ident {
	identifier, _ := ast.Unparen(expression).(*ast.Ident)

	return identifier
}

// literalElements returns the elements of a slice literal in the order slog reads them. An indexed
// element puts the elements after it at positions other than their own, which shifts the pairing of
// keys and values, so such a literal of them cannot be seen into; an attribute is one wherever it is,
// so the elements of a []slog.Attr are its elements in any order.
func (c *checker) literalElements(literal *ast.CompositeLit) ([]ast.Expr, bool) {
	var elements []ast.Expr
	keyed := false

	for _, element := range literal.Elts {
		if keyValue, ok := element.(*ast.KeyValueExpr); ok {
			element = keyValue.Value
			keyed = true
		}

		elements = append(elements, element)
	}

	if !keyed {
		return elements, true
	}

	slice, ok := types.Unalias(c.pass.TypesInfo.TypeOf(literal)).Underlying().(*types.Slice)

	return elements, ok && isNamed(slice.Elem(), slogPath, "Attr")
}

// sliceUses are the uses of a slice variable that change what it holds.
type sliceUses struct {
	// definitions are the values it is declared with, a nil one for a declaration without a value.
	definitions []ast.Expr
	// appends are the appends assigned back to it.
	appends []*ast.CallExpr
}

// leavesElements reports whether a call a slice is spread into leaves its elements as they are: one to
// log/slog, or to a forwarder, whose use of the slice is checked to.
func (c *checker) leavesElements(call *ast.CallExpr) bool {
	function, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
	if !ok || function.Pkg() == nil {
		return false
	}

	return function.Pkg().Path() == slogPath || c.pass.ImportObjectFact(function.Origin(), new(forwarder))
}

// keepsElements reports whether a use of a slice variable, with the nodes enclosing it, keeps the
// elements it holds as they were given: as a declaration's or an assignment's target, which usesOf
// examines, as the slice an append assigned back to it extends, in len or cap, spread into a call that
// leaves it as it is, ranged over, or with an element read.
func (c *checker) keepsElements(identifier *ast.Ident, stack []ast.Node, selfAppends map[*ast.CallExpr]bool) bool {
	if len(stack) == 0 {
		return false
	}

	switch parent := stack[len(stack)-1].(type) {
	case *ast.AssignStmt:
		return slices.Contains(parent.Lhs, ast.Expr(identifier))
	case *ast.ValueSpec:
		return slices.Contains(parent.Names, identifier)
	case *ast.CallExpr:
		switch {
		case len(parent.Args) == 0:
			return false
		case selfAppends[parent] && parent.Args[0] == identifier, c.isBuiltin(parent, "len"), c.isBuiltin(parent, "cap"):
			return true
		default:
			spread := parent.Ellipsis.IsValid() && parent.Args[len(parent.Args)-1] == identifier

			return spread && c.leavesElements(parent)
		}
	case *ast.RangeStmt:
		return parent.X == identifier
	case *ast.IndexExpr:
		if parent.X != identifier || len(stack) < 2 {
			return parent.X == identifier
		}

		// An element read, rather than written or addressed.
		switch grandparent := stack[len(stack)-2].(type) {
		case *ast.AssignStmt:
			return !slices.Contains(grandparent.Lhs, ast.Expr(parent))
		case *ast.UnaryExpr:
			return grandparent.Op != token.AND
		case *ast.IncDecStmt:
			return false
		case *ast.RangeStmt:
			return grandparent.Key != parent && grandparent.Value != parent
		default:
			return true
		}
	default:
		return false
	}
}

// usesOf returns how a slice variable is given what it holds within a node, when every use of it keeps
// its elements as they were given: its declarations, appends assigned back to it, and otherwise only
// reads, len and cap, ranging over it, and spreading it into a call that leaves it as it is. Any other
// use, another assignment, an alias, an element written or addressed, or the slice given to another
// call, may change what it holds, and the second result is false.
func (c *checker) usesOf(root ast.Node, variable *types.Var) (*sliceUses, bool) {
	typesInfo := c.pass.TypesInfo
	uses := &sliceUses{}
	selfAppends := make(map[*ast.CallExpr]bool)
	kept := true

	ast.PreorderStack(root, nil, func(node ast.Node, stack []ast.Node) bool {
		switch typed := node.(type) {
		case *ast.AssignStmt:
			for index, target := range typed.Lhs {
				identifier, ok := target.(*ast.Ident)
				if !ok || typesInfo.ObjectOf(identifier) != variable {
					continue
				}

				if len(typed.Lhs) != len(typed.Rhs) {
					kept = false

					break
				}

				value := typed.Rhs[index]
				if typesInfo.Defs[identifier] == variable {
					uses.definitions = append(uses.definitions, value)

					continue
				}

				call, ok := ast.Unparen(value).(*ast.CallExpr)
				if !ok || !c.isBuiltin(call, "append") || len(call.Args) == 0 || typesInfo.ObjectOf(identifierOf(call.Args[0])) != variable {
					kept = false

					break
				}

				uses.appends = append(uses.appends, call)
				selfAppends[call] = true
			}
		case *ast.ValueSpec:
			for index, name := range typed.Names {
				if typesInfo.Defs[name] != variable {
					continue
				}

				switch len(typed.Values) {
				case 0:
					uses.definitions = append(uses.definitions, nil)
				case len(typed.Names):
					uses.definitions = append(uses.definitions, typed.Values[index])
				default:
					kept = false
				}
			}
		case *ast.Ident:
			if typesInfo.ObjectOf(typed) == variable && !c.keepsElements(typed, stack, selfAppends) {
				kept = false
			}
		}

		return kept
	})

	return uses, kept
}

// definition returns the elements a local slice variable is declared with: those of a slice literal, or
// none for no value, nil or a make, whose nil elements slog writes one by one under !BADKEY, pairing
// nothing. Anything else cannot be seen into.
func (c *checker) definition(value ast.Expr) ([]ast.Expr, bool) {
	if value == nil {
		return nil, true
	}

	switch typed := ast.Unparen(value).(type) {
	case *ast.CompositeLit:
		return c.literalElements(typed)
	case *ast.Ident:
		_, isNil := c.pass.TypesInfo.ObjectOf(typed).(*types.Nil)

		return nil, isNil
	case *ast.CallExpr:
		return nil, c.isBuiltin(typed, "make")
	default:
		return nil, false
	}
}

// contribution is what a local slice variable is given in one place.
type contribution struct {
	elements []ast.Expr
	// reaches is whether it is given before the call it is spread into. What is appended after reaches
	// the call only in a later turn of a loop.
	reaches bool
}

// contributions returns what a local slice variable spread into a call is given, when it can be seen
// into: declared in a function, once, with a value that can be seen into, and then only appended to,
// with values that can be seen into, while every other use keeps its elements as they are.
func (c *checker) contributions(file *ast.File, variable *types.Var, call *ast.CallExpr) ([]*contribution, bool) {
	if variable.Parent() == nil || variable.Pkg() == nil || variable.Parent() == variable.Pkg().Scope() {
		return nil, false
	}

	// A local variable has one declaration; the length guards the index.
	uses, ok := c.usesOf(file, variable)
	if !ok || len(uses.definitions) != 1 {
		return nil, false
	}

	elements, ok := c.definition(uses.definitions[0])
	if !ok {
		return nil, false
	}

	contributions := []*contribution{{elements: elements, reaches: true}}

	for _, appended := range uses.appends {
		elements, ok := c.variadicArguments(appended, 1)
		if !ok {
			return nil, false
		}

		contributions = append(contributions, &contribution{elements: elements, reaches: appended.Pos() < call.Pos()})
	}

	return contributions, true
}

// checkSpread checks a local slice variable spread into a logging call, by what is given to it before
// the call. Alternating keys and values are checked only when what each declaration and append gives
// pairs up on its own, so that none can shift the pairing of another.
func (c *checker) checkSpread(file *ast.File, call *ast.CallExpr, spread ast.Expr) {
	identifier := identifierOf(spread)
	if identifier == nil {
		return
	}

	variable, ok := c.pass.TypesInfo.ObjectOf(identifier).(*types.Var)
	if !ok || variable == nil {
		return
	}

	contributions, ok := c.contributions(file, variable, call)
	if !ok {
		return
	}

	var attributes []*attribute

	// Attributes pair up on their own, so a []slog.Attr is paired as keys and values are.
	for _, contribution := range contributions {
		paired, complete := c.pair(contribution.elements)
		if !complete {
			return
		}

		if contribution.reaches {
			attributes = append(attributes, paired...)
		}
	}

	c.checkAttributes(attributes)
}
