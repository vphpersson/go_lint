// Package slog_ecs reports slog attributes that cost a log line its place in Elasticsearch. Every
// service's JSON lines are indexed with their attributes as top-level fields under one ECS mapping, in
// which error, user, url, file, source, server, group, tls and ECS's other field sets are objects: a
// line with a plain value under one of those names is refused whole, into a failure store nobody
// reads. An attribute named time, level or msg is a second key of a name slog writes itself, which
// leaves the line undecodable, and one named message overwrites the journal's raw line in the pipeline.
//
// Only attributes at the top level of a line are reported, those given to slog's logging functions and
// methods, With, and a Record's Add and AddAttrs, and to a function that forwards its variadic
// arguments to one of them, known across packages by a fact: within a group they are fields of the
// group's object. A slice literal spread into such a call is seen into, and so is a local slice
// variable, by the literals and appends assigned to it. A dotted key names a field within an object
// and is left alone, as is a key that is not a constant, a logger derived with WithGroup, and a value
// whose JSON shape cannot be told from its type.
package slog_ecs

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const slogPath = "log/slog"

// The functions of log/slog that make a group, or a value of what they are given.
const (
	groupValueFunction = "GroupValue"
	groupAttrsFunction = "GroupAttrs"
	anyValueFunction   = "AnyValue"
)

const (
	fieldSetMessage   = "%q is an ECS object, and Elasticsearch refuses the whole line with a plain value there; log one of its fields, such as %s, with slog.Group(%q, ...) or a dotted key, or name the attribute for what it holds"
	errorMessage      = "%q is an ECS object, and Elasticsearch refuses the whole line with a plain value there; put the error in the context with WithError and log with ErrorContext, which utils_go's error logger writes as the error object"
	slogKeyMessage    = "%q is a key slog writes itself, and a second one leaves the line undecodable JSON; name the attribute for what it holds, or put it in a group"
	messageKeyMessage = "%q overwrites the journal's raw line in the log pipeline; name the attribute for what it holds, or put it in a group"
)

var Analyzer = &analysis.Analyzer{
	Name:      "slogecs",
	Doc:       "Reports a top-level slog attribute that Elasticsearch refuses or corrupts the line over: a plain value under a name ECS defines as an object (error, user, url, file, ...), or an attribute named time, level, msg or message.",
	Run:       run,
	FactTypes: []analysis.Fact{new(forwarder), new(derivesGroup), new(groupedField)},
}

// arguments is what the variadic arguments of a logging call are.
type arguments int

const (
	// keyValues are alternating keys and values, or attributes, as Info and With take them.
	keyValues arguments = iota
	// attributesOnly are attributes only, as LogAttrs takes them.
	attributesOnly
)

// logCall is where a logging call's attributes begin among its arguments, and what they are.
type logCall struct {
	first     int
	arguments arguments
}

// loggerCalls are the functions of log/slog, and the methods of its Logger of the same names, whose
// arguments become attributes at the top level of a line.
var loggerCalls = map[string]*logCall{
	"Debug":        {first: 1, arguments: keyValues},
	"Info":         {first: 1, arguments: keyValues},
	"Warn":         {first: 1, arguments: keyValues},
	"Error":        {first: 1, arguments: keyValues},
	"DebugContext": {first: 2, arguments: keyValues},
	"InfoContext":  {first: 2, arguments: keyValues},
	"WarnContext":  {first: 2, arguments: keyValues},
	"ErrorContext": {first: 2, arguments: keyValues},
	"Log":          {first: 3, arguments: keyValues},
	"LogAttrs":     {first: 3, arguments: attributesOnly},
	"With":         {first: 0, arguments: keyValues},
}

// recordCalls are the methods of a slog.Record that add attributes at the top level of its line.
var recordCalls = map[string]*logCall{
	"Add":      {first: 0, arguments: keyValues},
	"AddAttrs": {first: 0, arguments: attributesOnly},
}

type checker struct {
	pass *analysis.Pass
	// reported are the positions reported at, so that a local slice spread into several calls is
	// reported once.
	reported map[token.Pos]bool
	// grouping is what is known of the loggers derived with WithGroup.
	grouping *grouping
}

// variadicArguments returns a call's variadic arguments from the index on: the arguments themselves,
// or the elements of a slice literal spread into the call. A slice spread from elsewhere cannot be seen
// into.
func (c *checker) variadicArguments(call *ast.CallExpr, first int) ([]ast.Expr, bool) {
	if !call.Ellipsis.IsValid() {
		return call.Args[first:], true
	}

	if len(call.Args) != first+1 {
		return nil, false
	}

	literal, ok := ast.Unparen(call.Args[first]).(*ast.CompositeLit)
	if !ok {
		return nil, false
	}

	return c.literalElements(literal)
}

// receiverOf returns the expression a method call is made on, and the arguments after it: a method
// expression, (*slog.Logger).Info(logger, ...), is given its receiver as its first argument. For a
// method value the expression is the call's selector, through which the embedded fields a promoted
// method is reached by are known. A call of a function has no receiver.
func (c *checker) receiverOf(call *ast.CallExpr) (ast.Expr, []ast.Expr) {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil, call.Args
	}

	selection := c.pass.TypesInfo.Selections[selector]
	switch {
	case selection == nil:
		return nil, call.Args
	case selection.Kind() == types.MethodExpr:
		if len(call.Args) == 0 {
			return nil, nil
		}

		return call.Args[0], call.Args[1:]
	default:
		return selector, call.Args
	}
}

// logCallOf returns where a call's top-level attributes are, if it is a logging call, or nil: a call
// to slog, or to a forwarder, made on and with no logger derived with WithGroup.
func (c *checker) logCallOf(call *ast.CallExpr) *logCall {
	function, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
	if !ok || function.Pkg() == nil {
		return nil
	}

	receiver, arguments := c.receiverOf(call)
	shift := len(call.Args) - len(arguments)

	if function.Pkg().Path() != slogPath {
		var fact forwarder
		if !c.pass.ImportObjectFact(function.Origin(), &fact) {
			return nil
		}

		// The arguments are forwarded to a logger the call is made on or with, or held by them.
		fixed := function.Signature().Params().Len() - 1
		holders := arguments[:min(fixed, len(arguments))]
		if receiver != nil {
			holders = append([]ast.Expr{receiver}, holders...)
		}

		for _, holder := range holders {
			if c.grouping.isGrouped(holder) || c.grouping.holdsGrouped(c.pass.TypesInfo.TypeOf(holder), 0) {
				return nil
			}
		}

		return &logCall{first: fixed + shift, arguments: fact.Arguments}
	}

	if function.Signature().Recv() == nil {
		return loggerCalls[function.Name()]
	}

	var found *logCall

	switch receiverType := function.Signature().Recv().Type(); {
	case isNamed(dereference(receiverType), slogPath, "Logger"):
		found = loggerCalls[function.Name()]
		if receiver == nil || c.grouping.isGrouped(receiver) {
			return nil
		}
	case isNamed(dereference(receiverType), slogPath, "Record"):
		found = recordCalls[function.Name()]
	}

	if found == nil {
		return nil
	}

	return &logCall{first: found.first + shift, arguments: found.arguments}
}

// dereference returns what a pointer type points to, or the type itself.
func dereference(typ types.Type) types.Type {
	if pointer, ok := typ.(*types.Pointer); ok {
		return pointer.Elem()
	}

	return typ
}

// checkWithGroup reports a group a logger opens at the top level of its lines under a key slog writes
// itself, or message.
func (c *checker) checkWithGroup(call *ast.CallExpr) {
	function, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
	if !ok || function.Name() != "WithGroup" || function.Pkg() == nil || function.Pkg().Path() != slogPath {
		return
	}

	signatureReceiver := function.Signature().Recv()
	if signatureReceiver == nil || !isNamed(dereference(signatureReceiver.Type()), slogPath, "Logger") {
		return
	}

	receiver, arguments := c.receiverOf(call)
	if receiver == nil || len(arguments) != 1 || c.grouping.isGrouped(receiver) {
		return
	}

	c.checkConstantKey(arguments[0], shapeObject)
}

func run(pass *analysis.Pass) (any, error) {
	if pass.TypesInfo == nil {
		return nil, nil
	}

	c := &checker{pass: pass, reported: make(map[token.Pos]bool), grouping: newGrouping(pass)}
	c.exportForwarders()

	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}

			c.checkWithGroup(call)

			found := c.logCallOf(call)
			if found == nil || found.first > len(call.Args) {
				return true
			}

			arguments, ok := c.variadicArguments(call, found.first)
			if !ok {
				// A slice spread from a variable is seen into when it is local.
				if len(call.Args) == found.first+1 {
					c.checkSpread(file, call, call.Args[found.first])
				}

				return true
			}

			switch found.arguments {
			case keyValues:
				c.checkKeyValues(arguments)
			case attributesOnly:
				for _, argument := range arguments {
					c.checkAttr(argument)
				}
			}

			return true
		})
	}

	return nil, nil
}
