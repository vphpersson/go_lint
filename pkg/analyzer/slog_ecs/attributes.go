package slog_ecs

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"
)

// slogFunction returns the name of the log/slog package function a call calls, or "".
func (c *checker) slogFunction(call *ast.CallExpr) string {
	function, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
	if !ok || function.Pkg() == nil || function.Pkg().Path() != slogPath || function.Signature().Recv() != nil {
		return ""
	}

	return function.Name()
}

// constantString returns the value of a constant string expression.
func (c *checker) constantString(expression ast.Expr) (string, bool) {
	value := c.pass.TypesInfo.Types[expression].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}

	return constant.StringVal(value), true
}

// checkKey reports an attribute at the top level of a line, at its key, if its name or the shape of
// its value is one Elasticsearch refuses the line over.
func (c *checker) checkKey(node ast.Node, key string, valueShape shape) {
	// An empty key is dropped by slog. A dotted key, which names a field within an object, is no name
	// in either list.
	if key == "" {
		return
	}

	switch {
	case slogKeys[key]:
		c.report(node, slogKeyMessage, key)
	case key == messageKey:
		c.report(node, messageKeyMessage, key)
	case valueShape != shapeScalar:
		return
	case key == errorFieldSet:
		c.report(node, errorMessage, key)
	default:
		if example, ok := fieldSets[key]; ok {
			c.report(node, fieldSetMessage, key, example, key)
		}
	}
}

// report reports at a node, once.
func (c *checker) report(node ast.Node, format string, arguments ...any) {
	if c.reported[node.Pos()] {
		return
	}

	c.reported[node.Pos()] = true
	c.pass.Reportf(node.Pos(), format, arguments...)
}

// checkConstantKey checks an attribute whose key is the expression, if the key is a constant.
func (c *checker) checkConstantKey(keyExpression ast.Expr, valueShape shape) {
	if key, ok := c.constantString(keyExpression); ok {
		c.checkKey(keyExpression, key, valueShape)
	}
}

// attrFields returns the key and value of a slog.Attr composite literal, keyed or not.
func attrFields(literal *ast.CompositeLit) (ast.Expr, ast.Expr) {
	var key, value ast.Expr

	for index, element := range literal.Elts {
		if keyValue, ok := element.(*ast.KeyValueExpr); ok {
			if identifier, ok := keyValue.Key.(*ast.Ident); ok {
				switch identifier.Name {
				case "Key":
					key = keyValue.Value
				case "Value":
					value = keyValue.Value
				}
			}

			continue
		}

		switch index {
		case 0:
			key = element
		case 1:
			value = element
		}
	}

	return key, value
}

// checkKeyValue checks an attribute of a key and a value at the top level of a line: under a constant
// key, or, under the empty key, the attributes of a group value, which slog writes in its place.
func (c *checker) checkKeyValue(keyExpression ast.Expr, valueExpression ast.Expr) {
	key, ok := c.constantString(keyExpression)
	switch {
	case !ok:
		return
	case key == "":
		c.inlineGroup(valueExpression)
	case c.isEmptyGroup(valueExpression):
		// slog writes nothing for a group without attributes.
		return
	default:
		c.checkKey(keyExpression, key, c.shapeOfExpression(valueExpression))
	}
}

// isEmptyGroup reports whether an expression is a group value without attributes.
func (c *checker) isEmptyGroup(expression ast.Expr) bool {
	call, ok := ast.Unparen(expression).(*ast.CallExpr)
	if !ok || c.slogFunction(call) != groupValueFunction {
		return false
	}

	arguments, ok := c.variadicArguments(call, 0)

	return ok && len(arguments) == 0
}

// inlineGroup checks the attributes of a group value without a key, which slog writes in its place, at
// the top level: a GroupValue, or a []slog.Attr, which slog makes a group of.
func (c *checker) inlineGroup(expression ast.Expr) {
	switch typed := ast.Unparen(expression).(type) {
	case *ast.CallExpr:
		switch c.slogFunction(typed) {
		case groupValueFunction:
			if arguments, ok := c.variadicArguments(typed, 0); ok {
				for _, argument := range arguments {
					c.checkAttr(argument)
				}
			}
		case anyValueFunction:
			if len(typed.Args) == 1 {
				c.inlineGroup(typed.Args[0])
			}
		}
	case *ast.CompositeLit:
		// Only a []slog.Attr itself, not a type of its own, is a group to slog.
		slice, ok := types.Unalias(c.pass.TypesInfo.TypeOf(typed)).(*types.Slice)
		if !ok || !isNamed(slice.Elem(), slogPath, "Attr") {
			return
		}

		elements, _ := c.literalElements(typed)
		for _, element := range elements {
			c.checkAttr(element)
		}
	}
}

// checkAttr checks an expression of type slog.Attr at the top level of a line, when it is one of
// slog's attribute constructors or a composite literal; an attribute made elsewhere cannot be seen.
func (c *checker) checkAttr(expression ast.Expr) {
	switch typed := ast.Unparen(expression).(type) {
	case *ast.CallExpr:
		if len(typed.Args) == 0 {
			return
		}

		keyExpression := typed.Args[0]

		switch name := c.slogFunction(typed); {
		case scalarAttrConstructors[name]:
			c.checkConstantKey(keyExpression, shapeScalar)
		case name == "Any":
			if len(typed.Args) == 2 {
				c.checkKeyValue(keyExpression, typed.Args[1])
			}
		case name == "Group", name == groupAttrsFunction:
			c.checkGroup(typed, name == groupAttrsFunction)
		}
	case *ast.CompositeLit:
		if !isNamed(c.pass.TypesInfo.TypeOf(typed), slogPath, "Attr") {
			return
		}

		keyExpression, valueExpression := attrFields(typed)
		switch {
		case keyExpression == nil:
			// Without a key, a group value is written in its place.
			if valueExpression != nil {
				c.inlineGroup(valueExpression)
			}
		case valueExpression == nil:
			c.checkConstantKey(keyExpression, shapeUnknown)
		default:
			c.checkKeyValue(keyExpression, valueExpression)
		}
	}
}

// checkGroup checks a call to slog.Group, which takes keys and values, or to slog.GroupAttrs, which
// takes attributes. A group without a key has its attributes written in its place, at the top level,
// and a group without attributes is not written at all.
func (c *checker) checkGroup(call *ast.CallExpr, takesAttributes bool) {
	keyExpression := call.Args[0]
	arguments, seen := c.variadicArguments(call, 1)

	key, ok := c.constantString(keyExpression)
	switch {
	case !ok:
		return
	case key == "":
		if !seen {
			return
		}

		if !takesAttributes {
			c.checkKeyValues(arguments)

			return
		}

		for _, argument := range arguments {
			c.checkAttr(argument)
		}
	case seen && len(arguments) == 0:
		return
	default:
		c.checkKey(keyExpression, key, shapeObject)
	}
}

// attribute is one attribute among alternating keys and values: a key with its value, or an Attr.
type attribute struct {
	key   ast.Expr
	value ast.Expr
	attr  ast.Expr
}

// pair splits alternating keys and values into attributes as slog does: a string is a key taking the
// argument after it as its value, an Attr is an attribute, and anything else is a value of its own,
// written under !BADKEY. complete reports whether every argument was accounted for: pairing stops at a
// key with no value after it, and at an interface, whose dynamic type decides what it is.
func (c *checker) pair(arguments []ast.Expr) ([]*attribute, bool) {
	var attributes []*attribute

	for index := 0; index < len(arguments); {
		argument := arguments[index]

		typ := c.pass.TypesInfo.TypeOf(argument)
		switch {
		case typ == nil:
			return attributes, false
		case isString(typ):
			if index+1 >= len(arguments) {
				return attributes, false
			}

			attributes = append(attributes, &attribute{key: argument, value: arguments[index+1]})
			index += 2
		case isNamed(typ, slogPath, "Attr"):
			attributes = append(attributes, &attribute{attr: argument})
			index++
		case types.IsInterface(typ):
			return attributes, false
		default:
			index++
		}
	}

	return attributes, true
}

// checkAttributes checks attributes at the top level of a line.
func (c *checker) checkAttributes(attributes []*attribute) {
	for _, attribute := range attributes {
		if attribute.attr != nil {
			c.checkAttr(attribute.attr)
		} else {
			c.checkKeyValue(attribute.key, attribute.value)
		}
	}
}

// checkKeyValues checks alternating keys and values at the top level of a line, as far as slog's
// pairing of them can be followed.
func (c *checker) checkKeyValues(arguments []ast.Expr) {
	attributes, _ := c.pair(arguments)
	c.checkAttributes(attributes)
}
