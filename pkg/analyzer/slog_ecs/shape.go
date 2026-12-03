package slog_ecs

import (
	"go/ast"
	"go/types"
)

// shape is how a value is written in a JSON line, as far as an ECS object can hold it.
type shape int

const (
	// shapeUnknown is a value whose shape cannot be told from its type, such as an interface or a
	// LogValuer; it is never reported.
	shapeUnknown shape = iota
	// shapeScalar is a value written as a string, number or boolean, or as an array of them.
	shapeScalar
	// shapeObject is a value written as an object, or as an array of objects.
	shapeObject
)

// scalarAttrConstructors are slog's attribute constructors whose value is always a plain value.
var scalarAttrConstructors = map[string]bool{
	"String":   true,
	"Int":      true,
	"Int64":    true,
	"Uint64":   true,
	"Float64":  true,
	"Bool":     true,
	"Duration": true,
	"Time":     true,
}

// scalarValueConstructors are slog's Value constructors whose value is always a plain value.
var scalarValueConstructors = map[string]bool{
	"StringValue":   true,
	"IntValue":      true,
	"Int64Value":    true,
	"Uint64Value":   true,
	"Float64Value":  true,
	"BoolValue":     true,
	"DurationValue": true,
	"TimeValue":     true,
}

// isNamed reports whether a type is the named type of the package path and name.
func isNamed(typ types.Type, path string, name string) bool {
	named, ok := types.Unalias(typ).(*types.Named)
	if !ok {
		return false
	}

	object := named.Obj()

	return object.Pkg() != nil && object.Pkg().Path() == path && object.Name() == name
}

// isString reports whether a type is string itself, the one type slog takes a key of: a key of another
// string type is not a string to its type switch, and is written as a value under !BADKEY.
func isString(typ types.Type) bool {
	basic, ok := types.Unalias(typ).(*types.Basic)

	return ok && (basic.Kind() == types.String || basic.Kind() == types.UntypedString)
}

// method is a method slog's JSON handler or encoding/json looks for, by its name and the signature of
// the interface it belongs to.
type method int

const (
	logValueMethod method = iota
	marshalJSONMethod
	errorMethod
	marshalTextMethod
)

var methodNames = map[method]string{
	logValueMethod:    "LogValue",
	marshalJSONMethod: "MarshalJSON",
	errorMethod:       "Error",
	marshalTextMethod: "MarshalText",
}

// isBytesAndError reports whether a tuple is ([]byte, error).
func isBytesAndError(results *types.Tuple) bool {
	return results.Len() == 2 &&
		types.Identical(results.At(0).Type(), types.NewSlice(types.Typ[types.Byte])) &&
		types.Identical(results.At(1).Type(), types.Universe.Lookup("error").Type())
}

// hasMethod reports whether a type's method set has the method, with the signature of the interface it
// belongs to: slog.LogValuer, json.Marshaler, error or encoding.TextMarshaler. A method of the name and
// another signature does not make the type one of them.
func hasMethod(typ types.Type, wanted method) bool {
	selection := types.NewMethodSet(typ).Lookup(nil, methodNames[wanted])
	if selection == nil {
		return false
	}

	signature, ok := selection.Type().(*types.Signature)
	if !ok || signature.Params().Len() != 0 {
		return false
	}

	results := signature.Results()

	switch wanted {
	case logValueMethod:
		return results.Len() == 1 && isNamed(results.At(0).Type(), slogPath, "Value")
	case errorMethod:
		return results.Len() == 1 && types.Identical(results.At(0).Type(), types.Typ[types.String])
	default:
		return isBytesAndError(results)
	}
}

// isTime reports whether a type is a time.Time, or a pointer to one: slog writes a time itself, and
// encoding/json writes one as a string.
func isTime(typ types.Type) bool {
	return isNamed(dereference(types.Unalias(typ)), "time", "Time")
}

// shapeOfType is how a value of a type is written by slog's JSON handler: what slog makes of the value
// first, then what encoding/json does with it. encoded is whether the value is within one encoding/json
// writes, an element or a pointer's target, to which slog's handling of LogValuers and errors does not
// reach. depth bounds the descent into element types.
func shapeOfType(typ types.Type, encoded bool, depth int) shape {
	const maxDepth = 8
	if depth > maxDepth {
		return shapeUnknown
	}

	typ = types.Unalias(typ)

	if _, ok := typ.(*types.TypeParam); ok {
		return shapeUnknown
	}

	if isTime(typ) {
		return shapeScalar
	}

	// What an interface holds decides how it is written, but for an error, which the handler writes as
	// its message.
	if types.IsInterface(typ) {
		if !encoded && hasMethod(typ, errorMethod) {
			return shapeScalar
		}

		return shapeUnknown
	}

	switch {
	case !encoded && hasMethod(typ, logValueMethod):
		// Resolved to a value of its own when the line is written.
		return shapeUnknown
	case hasMethod(typ, marshalJSONMethod):
		return shapeUnknown
	case !encoded && hasMethod(typ, errorMethod):
		// The JSON handler writes an error that is not a json.Marshaler as its message.
		return shapeScalar
	case hasMethod(typ, marshalTextMethod):
		return shapeScalar
	}

	switch underlying := typ.Underlying().(type) {
	case *types.Basic:
		if underlying.Info()&(types.IsBoolean|types.IsNumeric|types.IsString) != 0 {
			return shapeScalar
		}

		return shapeUnknown
	case *types.Struct, *types.Map:
		// A slog.Value, a struct, is among them: what it holds cannot be told, and an object is never
		// reported.
		return shapeObject
	case *types.Pointer:
		return shapeOfType(underlying.Elem(), true, depth+1)
	case *types.Slice:
		// An array of plain values is refused under an object as one value is, and an array of objects
		// is taken. slog writes a []Attr as a group, which its elements, structs, agree with.
		return shapeOfElement(underlying.Elem(), depth)
	case *types.Array:
		// An array held in an interface is not addressable, nor are its elements, so their own methods
		// are the ones encoding/json calls.
		return shapeOfType(underlying.Elem(), true, depth+1)
	default:
		return shapeUnknown
	}
}

// shapeOfElement is how an element of a slice is written. A slice's elements are addressable, so
// encoding/json calls the methods of a pointer to one.
func shapeOfElement(element types.Type, depth int) shape {
	if !isTime(element) && !types.IsInterface(element) {
		pointer := types.NewPointer(element)

		switch {
		case hasMethod(pointer, marshalJSONMethod):
			return shapeUnknown
		case hasMethod(pointer, marshalTextMethod):
			return shapeScalar
		}
	}

	return shapeOfType(element, true, depth+1)
}

// shapeOfExpression is how the value of an expression is written, seeing into slog's Value
// constructors before falling back on the expression's type.
func (c *checker) shapeOfExpression(expression ast.Expr) shape {
	expression = ast.Unparen(expression)

	if call, ok := expression.(*ast.CallExpr); ok {
		name := c.slogFunction(call)
		switch {
		case scalarValueConstructors[name]:
			return shapeScalar
		case name == groupValueFunction:
			return shapeObject
		case name == anyValueFunction:
			if len(call.Args) == 1 {
				return c.shapeOfExpression(call.Args[0])
			}

			return shapeUnknown
		}
	}

	typ := c.pass.TypesInfo.TypeOf(expression)
	if typ == nil {
		return shapeUnknown
	}

	return shapeOfType(typ, false, 0)
}
