package slog_ecs

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// derivesGroup is a fact about a function that returns a logger or handler derived with WithGroup:
// what is logged through its result is written within the group.
type derivesGroup struct{}

func (*derivesGroup) AFact() {}

func (*derivesGroup) String() string {
	return "returns a grouped logger"
}

// groupedField is a fact about a struct field given a logger or handler derived with WithGroup: what is
// logged through it, or through a method of its struct, may be written within the group.
type groupedField struct{}

func (*groupedField) AFact() {}

func (*groupedField) String() string {
	return "holds a grouped logger"
}

// grouping is what is known in a package of the loggers and handlers derived with WithGroup.
type grouping struct {
	pass *analysis.Pass
	// objects are the variables, fields and parameters that may be given a grouped value.
	objects map[types.Object]bool
	// functions are the package's functions that may return a grouped value.
	functions map[*types.Func]bool
}

// origin returns the generic object an object of an instantiated type stands for, so that a field is
// one object whatever its struct is instantiated with.
func origin(object types.Object) types.Object {
	if variable, ok := object.(*types.Var); ok {
		return variable.Origin()
	}

	return object
}

// marked reports whether a variable, field or parameter may be given a grouped value: in this package,
// or, for a field, in the package that declares it.
func (g *grouping) marked(object types.Object) bool {
	if object == nil {
		return false
	}

	object = origin(object)
	if g.objects[object] {
		return true
	}

	field, ok := object.(*types.Var)

	return ok && field.IsField() && field.Pkg() != nil && field.Pkg() != g.pass.Pkg && g.pass.ImportObjectFact(field, new(groupedField))
}

// holdsGrouped reports whether a type is a struct, or a pointer to one, with a field given a grouped
// logger, directly or in a struct embedded in it: a method of it may log through that field.
func (g *grouping) holdsGrouped(typ types.Type, depth int) bool {
	const maxDepth = 4
	if typ == nil || depth > maxDepth {
		return false
	}

	structure, ok := dereference(types.Unalias(typ)).Underlying().(*types.Struct)
	if !ok {
		return false
	}

	for field := range structure.Fields() {
		if g.marked(field) || (field.Embedded() && g.holdsGrouped(field.Type(), depth+1)) {
			return true
		}
	}

	return false
}

// fieldsGrouped reports whether a selection passes through, or ends at, a field given a grouped value:
// a promoted method of a logger embedded in a struct is the embedded logger's.
func (g *grouping) fieldsGrouped(selection *types.Selection) bool {
	indices := selection.Index()

	// A method's last index is the method's own; every index of a field's is a field.
	fields := len(indices)
	if selection.Kind() != types.FieldVal {
		fields--
	}

	typ := selection.Recv()
	for _, index := range indices[:max(fields, 0)] {
		if pointer, ok := typ.Underlying().(*types.Pointer); ok {
			typ = pointer.Elem()
		}

		structure, ok := typ.Underlying().(*types.Struct)
		if !ok || index >= structure.NumFields() {
			return false
		}

		field := structure.Field(index)
		if g.marked(field) {
			return true
		}

		typ = field.Type()
	}

	return false
}

// isGrouped reports whether an expression's value may be a logger or handler derived with WithGroup,
// following what it is derived from: the receivers of With and WithGroup, the variables, fields and
// parameters given grouped values, the functions returning them, and, through any other call, what
// the call is made on and with.
func (g *grouping) isGrouped(expression ast.Expr) bool {
	typesInfo := g.pass.TypesInfo

	switch typed := ast.Unparen(expression).(type) {
	case *ast.Ident:
		return g.marked(typesInfo.ObjectOf(typed))
	case *ast.SelectorExpr:
		if selection := typesInfo.Selections[typed]; selection != nil {
			if g.fieldsGrouped(selection) {
				return true
			}

			// A method may log through a field of its receiver.
			if selection.Kind() == types.MethodVal && g.holdsGrouped(selection.Recv(), 0) {
				return true
			}
		} else if g.marked(typesInfo.ObjectOf(typed.Sel)) {
			return true
		}

		return g.isGrouped(typed.X)
	case *ast.CallExpr:
		return g.callGrouped(typed)
	case *ast.UnaryExpr:
		return g.isGrouped(typed.X)
	case *ast.StarExpr:
		return g.isGrouped(typed.X)
	case *ast.IndexExpr:
		return g.isGrouped(typed.X)
	case *ast.IndexListExpr:
		return g.isGrouped(typed.X)
	case *ast.TypeAssertExpr:
		return g.isGrouped(typed.X)
	case *ast.FuncLit:
		signature, _ := typesInfo.TypeOf(typed).(*types.Signature)

		return g.returnsGrouped(typed.Body, signature)
	case *ast.CompositeLit:
		return g.literalGrouped(typed)
	default:
		return false
	}
}

// literalGrouped reports whether a map, slice or array literal holds a grouped value. A struct
// literal is not grouped as a whole: its fields are, one by one.
func (g *grouping) literalGrouped(literal *ast.CompositeLit) bool {
	if typ := g.pass.TypesInfo.TypeOf(literal); typ == nil {
		return false
	} else if _, ok := typ.Underlying().(*types.Struct); ok {
		return false
	}

	for _, element := range literal.Elts {
		if keyValue, ok := element.(*ast.KeyValueExpr); ok {
			element = keyValue.Value
		}

		if g.isGrouped(element) {
			return true
		}
	}

	return false
}

// callGrouped reports whether a call's result may be a grouped logger or handler.
func (g *grouping) callGrouped(call *ast.CallExpr) bool {
	typesInfo := g.pass.TypesInfo

	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		switch selector.Sel.Name {
		case "WithGroup":
			// WithGroup("") returns what it is called on.
			if len(call.Args) == 1 {
				if value := typesInfo.Types[call.Args[0]].Value; value != nil && value.Kind() == constant.String && constant.StringVal(value) == "" {
					return g.isGrouped(selector.X)
				}
			}

			return true
		case "With", "WithAttrs":
			return g.isGrouped(selector.X)
		}
	}

	if function, ok := typeutil.Callee(typesInfo, call).(*types.Func); ok {
		function = function.Origin()
		if g.functions[function] || (function.Pkg() != g.pass.Pkg && g.pass.ImportObjectFact(function, new(derivesGroup))) {
			return true
		}
	}

	// A call may hand back what it is made on or with, as slog.New does a handler.
	if g.isGrouped(call.Fun) {
		return true
	}

	for _, argument := range call.Args {
		if g.isGrouped(argument) {
			return true
		}
	}

	return false
}

// returnsGrouped reports whether a function body may return a grouped value: a result expression that
// is one, or, at a bare return, a named result given one. A function literal's returns within it are
// its own.
func (g *grouping) returnsGrouped(body *ast.BlockStmt, signature *types.Signature) bool {
	if body == nil {
		return false
	}

	found := false

	ast.Inspect(body, func(node ast.Node) bool {
		if found {
			return false
		}

		switch typed := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(typed.Results) == 0 && signature != nil {
				for index := range signature.Results().Len() {
					found = found || g.marked(signature.Results().At(index))
				}
			}

			for _, result := range typed.Results {
				found = found || g.isGrouped(result)
			}
		}

		return !found
	})

	return found
}

// assignment is a value given to a variable, field or parameter.
type assignment struct {
	target types.Object
	value  ast.Expr
}

// function is a function declared in the package, with its body.
type function struct {
	object *types.Func
	body   *ast.BlockStmt
}

// collect returns the values the package gives its variables, fields and parameters, and the functions
// it declares.
func (g *grouping) collect() ([]*assignment, []*function) {
	typesInfo := g.pass.TypesInfo

	var assignments []*assignment
	add := func(target types.Object, value ast.Expr) {
		if target != nil && value != nil {
			assignments = append(assignments, &assignment{target: origin(target), value: value})
		}
	}

	var functions []*function

	for _, file := range g.pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch typed := node.(type) {
			case *ast.FuncDecl:
				if object, ok := typesInfo.Defs[typed.Name].(*types.Func); ok && typed.Body != nil {
					functions = append(functions, &function{object: object, body: typed.Body})
				}
			case *ast.AssignStmt:
				if len(typed.Lhs) == len(typed.Rhs) {
					for index, target := range typed.Lhs {
						add(objectOf(typesInfo, target), typed.Rhs[index])
					}
				}
			case *ast.ValueSpec:
				if len(typed.Names) == len(typed.Values) {
					for index, name := range typed.Names {
						add(typesInfo.ObjectOf(name), typed.Values[index])
					}
				}
			case *ast.RangeStmt:
				// What is ranged over is given to the key and value.
				for _, target := range []ast.Expr{typed.Key, typed.Value} {
					if target != nil {
						add(objectOf(typesInfo, target), typed.X)
					}
				}
			case *ast.CompositeLit:
				g.collectFields(typed, add)
			case *ast.CallExpr:
				g.collectParameters(typed, add)
			}

			return true
		})
	}

	return assignments, functions
}

// collectFields adds the values a struct literal gives its fields, keyed or in order.
func (g *grouping) collectFields(literal *ast.CompositeLit, add func(types.Object, ast.Expr)) {
	typ := g.pass.TypesInfo.TypeOf(literal)
	if typ == nil {
		return
	}

	structure, ok := typ.Underlying().(*types.Struct)
	if !ok {
		return
	}

	for index, element := range literal.Elts {
		if keyValue, ok := element.(*ast.KeyValueExpr); ok {
			if identifier, ok := keyValue.Key.(*ast.Ident); ok {
				add(g.pass.TypesInfo.ObjectOf(identifier), keyValue.Value)
			}

			continue
		}

		if index < structure.NumFields() {
			add(structure.Field(index), element)
		}
	}
}

// collectParameters adds the arguments a call gives the parameters of the function it calls.
func (g *grouping) collectParameters(call *ast.CallExpr, add func(types.Object, ast.Expr)) {
	function, ok := typeutil.Callee(g.pass.TypesInfo, call).(*types.Func)
	if !ok || call.Ellipsis.IsValid() {
		return
	}

	signature := function.Signature()
	parameters := signature.Params()

	arguments := call.Args
	// A method expression is given its receiver first.
	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if selection := g.pass.TypesInfo.Selections[selector]; selection != nil && selection.Kind() == types.MethodExpr && len(arguments) > 0 {
			arguments = arguments[1:]
		}
	}

	for index, argument := range arguments {
		switch {
		case index < parameters.Len()-1, index < parameters.Len() && !signature.Variadic():
			add(parameters.At(index), argument)
		case signature.Variadic() && parameters.Len() > 0:
			add(parameters.At(parameters.Len()-1), argument)
		}
	}
}

// objectOf returns the variable or field an assignment's left-hand side is.
func objectOf(typesInfo *types.Info, expression ast.Expr) types.Object {
	switch typed := ast.Unparen(expression).(type) {
	case *ast.Ident:
		return typesInfo.ObjectOf(typed)
	case *ast.SelectorExpr:
		return typesInfo.ObjectOf(typed.Sel)
	default:
		return nil
	}
}

// newGrouping finds the variables, fields, parameters and functions of the package that may hold or
// return a grouped logger or handler, and exports a fact for each such function, so that a package
// calling one knows.
func newGrouping(pass *analysis.Pass) *grouping {
	g := &grouping{pass: pass, objects: make(map[types.Object]bool), functions: make(map[*types.Func]bool)}

	// log/slog derives its own loggers and handlers, which says nothing of a caller's.
	if pass.Pkg.Path() == slogPath {
		return g
	}

	assignments, functions := g.collect()

	for changed := true; changed; {
		changed = false

		for _, assignment := range assignments {
			if !g.objects[assignment.target] && g.isGrouped(assignment.value) {
				g.objects[assignment.target] = true
				changed = true
			}
		}

		for _, function := range functions {
			if !g.functions[function.object] && g.returnsGrouped(function.body, function.object.Signature()) {
				g.functions[function.object] = true
				changed = true
			}
		}
	}

	for _, function := range functions {
		if g.functions[function.object] {
			pass.ExportObjectFact(function.object, &derivesGroup{})
		}
	}

	for object := range g.objects {
		if field, ok := object.(*types.Var); ok && field.IsField() && field.Pkg() == pass.Pkg {
			pass.ExportObjectFact(field, &groupedField{})
		}
	}

	return g
}
