package verify

import (
	"fmt"
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/literalfit"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"strconv"
)

type bindings map[semantic.BindingID]term

func unsupported(node ast.Node, message string) error {
	span := node.Span()
	if span.Source != nil {
		return fmt.Errorf("%s:%d:%d: verification unsupported: %s", span.Source.Name, span.Start.Line, span.Start.Column, message)
	}
	return fmt.Errorf("verification unsupported: %s", message)
}

func (e *encoder) apply(fn function, args []term) (term, error) {
	return e.applyWithBindings(fn, args, nil)
}

func (e *encoder) applyWithBindings(fn function, args []term, captures bindings) (term, error) {
	// A callee owns its return boundary, even during a propagating argument expression.
	previousFlow := e.flow
	e.flow = nil
	defer func() { e.flow = previousFlow }()
	// Control targets and returned values cannot cross a call boundary.
	previousResult, previousTargets := e.controlResult, e.loopTargets
	e.controlResult = nil
	e.loopTargets = nil
	defer func() { e.controlResult, e.loopTargets = previousResult, previousTargets }()
	if err := e.signature(fn); err != nil {
		return term{}, unsupported(fn.node, err.Error())
	}
	depth := e.active[fn.node]
	if depth > 0 && e.maxRecursionDepth == 0 {
		return e.inductiveCall(fn, args)
	}
	return e.applyBody(fn, args, depth, captures)
}

func (e *encoder) bindArguments(fn function, args []term) (bindings, string, error) {
	if len(args) != len(fn.node.Parameters) {
		return nil, "", fmt.Errorf("contract or call parameter count mismatch")
	}
	env := make(bindings)
	safe := "true"
	params := fn.typ.Parameters()
	for i, param := range fn.node.Parameters {
		arg, err := e.widen(param, args[i], params[i].Type)
		if err != nil {
			return nil, "", err
		}
		id := e.analysis.Declarations[param]
		if id == 0 {
			return nil, "", unsupported(param, "missing resolved parameter")
		}
		env[id] = term{arg.value, "true", arg.typ}
		safe = app("and", safe, arg.safe)
	}
	return env, safe, nil
}

// Keep the argument terms available at the result boundary. Bindings alone
// omit the safety conditions carried by the original arguments.
func (e *encoder) applyBody(fn function, args []term, depth int, captures bindings) (term, error) {
	env, safe, err := e.bindArguments(fn, args)
	if err != nil {
		return term{}, err
	}
	maps.Copy(env, captures)
	// A reachable cutoff is an unsatisfied safety obligation, never a
	// successful proof obtained by assuming recursion away.
	if depth > 0 && depth >= e.maxRecursionDepth {
		typ := fn.typ.Arguments()[0]
		return term{e.placeholder(typ), "false", typ}, nil
	}
	e.active[fn.node] = depth + 1
	defer func() {
		if depth == 0 {
			delete(e.active, fn.node)
		} else {
			e.active[fn.node] = depth
		}
	}()
	e.controlResult = fn.typ.Arguments()[0]
	body, err := e.structuredFunction(fn.node.Body, e.controlResult, env)
	if err != nil {
		return term{}, err
	}

	result := e.result(body.typ, body.value, app("and", safe, body.safe))
	return e.checkBoundaries(fn, args, result)
}

func (e *encoder) valueStatement(stmt ast.Statement, env bindings) (term, error) {
	switch n := stmt.(type) {
	case *ast.ExpressionStatement:
		if n.Deferred {
			return term{}, unsupported(n, "defer statements")
		}
		return e.expression(n.Expression, env)
	case *ast.LetStatement:
		return e.bindLocal(n, env)
	case *ast.DestructureStatement:
		return e.immutableDestructure(n, env)
	default:
		return term{}, unsupported(stmt, fmt.Sprintf("statement %T", stmt))
	}
}

func (e *encoder) bindLocal(n *ast.LetStatement, env bindings) (term, error) {
	if n.Constant {
		return term{}, unsupported(n, "local const")
	}
	if n.Mutable && !e.localState() {
		return term{}, unsupported(n, "mutable locals require explicit loop verification")
	}
	id := e.analysis.Declarations[n.Name]
	if id == 0 {
		return term{}, unsupported(n, "missing local binding")
	}
	value, err := e.expression(n.Value, env)
	if err != nil {
		return term{}, err
	}
	value, err = e.widen(n, value, e.bindingType(id))
	if err != nil {
		return term{}, err
	}
	env[id] = term{value.value, "true", value.typ}
	return value, nil
}

func checkedLiteral(node ast.Expression, typ *types.Type) (term, bool, error) {
	switch n := node.(type) {
	case *ast.Boolean:
		return term{strconv.FormatBool(n.Value), "true", typ}, true, nil
	case *ast.UnitLiteral:
		return term{"true", "true", typ}, true, nil
	}
	if definedScalar(typ) {
		value, ok := definedLiteral(node, typ)
		return value, ok, nil
	}
	if typ.Kind() == types.Float {
		value, ok := floatLiteralTerm(node, typ)
		return value, ok, nil
	}
	if typ.Kind() != types.Integer {
		return term{}, false, nil
	}
	value, ok := literalfit.IntegerValue(node)
	if !ok {
		return term{}, false, nil
	}
	if !types.IntegerFitsBig(typ, value) {
		return term{}, true, unsupported(node, "integer literal out of range")
	}
	return term{numeral(value), "true", typ}, true, nil
}

func (e *encoder) identifier(n *ast.Identifier, typ *types.Type, env bindings) (term, error) {
	ref := e.analysis.References[n]
	if decl := e.constants[ref.Binding]; decl != nil {
		return e.checkedConstant(decl, typ)
	}
	t, ok := env[ref.Binding]
	if !ok || ref.Use != semantic.Read {
		return term{}, unsupported(n, "nonlocal or unsupported binding")
	}
	return e.refine(n, t, typ)
}

func (e *encoder) expressionValue(node ast.Expression, env bindings) (term, error) {
	e.budget--
	if e.budget < 0 {
		return term{}, unsupported(node, "expression expansion limit exceeded")
	}
	typ := e.nodeType(node)
	if err := e.register(typ); err != nil {
		return term{}, unsupported(node, err.Error())
	}
	if literal, ok, err := checkedLiteral(node, typ); ok {
		return literal, err
	}
	switch n := node.(type) {
	case *ast.StringLiteral:
		return e.textLiteral(n, typ)
	case *ast.Identifier:
		return e.identifier(n, typ, env)
	case *ast.PrefixExpression:
		return e.prefix(n, typ, env)
	case *ast.InfixExpression:
		return e.binary(n, typ, env)
	default:
		return e.compoundExpression(node, typ, env)
	}
}

func (e *encoder) compoundExpression(node ast.Expression, typ *types.Type, env bindings) (term, error) {
	switch n := node.(type) {
	case *ast.PropagateExpression:
		return e.propagate(n, typ, env)
	case *ast.IfExpression:
		return e.controlIf(n, typ, env)
	case *ast.CallExpression:
		return e.call(n, typ, env)
	case *ast.MatchExpression:
		return e.controlMatch(n, typ, env)
	case *ast.FunctionLiteral:
		return term{}, unsupported(n, "first-class closures and bound method values")
	case *ast.MacroExpansion:
		return e.macroValue(n, typ, env)
	default:
		return e.compositeExpression(node, typ, env)
	}
}

// The expanded body has no independent exit boundary. Private declarations
// stay local; caller-originated declarations have distinct resolved IDs.
func (e *encoder) macroValue(n *ast.MacroExpansion, typ *types.Type, env bindings) (term, error) {
	scope := env.branch()
	value, err := e.controlArm(n.Body, typ, scope, "true")
	if err != nil {
		return term{}, err
	}
	e.exportMacro(n, env, scope.local)
	return term{value, "true", typ}, nil
}

func (e *encoder) exportMacro(n *ast.MacroExpansion, env, local bindings) {
	for id, v := range local {
		if _, exists := env[id]; exists {
			continue
		}
		if e.analysis.Bindings[id].Symbol.Context != n.Context {
			env[id] = v
		}
	}
}

func (e *encoder) compositeExpression(node ast.Expression, typ *types.Type, env bindings) (term, error) {
	switch n := node.(type) {
	case *ast.RecordLiteral:
		return e.record(n, typ, env)
	case *ast.TupleLiteral:
		return e.tuple(n, typ, env)
	case *ast.FieldExpression:
		return e.field(n, typ, env)
	case *ast.IndexExpression:
		return e.index(n, typ, env)
	case *ast.SliceExpression:
		return e.slice(n, typ, env)
	default:
		return e.collectionLiteral(node, typ, env)
	}
}

func (e *encoder) collectionLiteral(node ast.Expression, typ *types.Type, env bindings) (term, error) {
	switch n := node.(type) {
	case *ast.ArrayLiteral:
		return e.arrayLiteral(n, typ, env)
	case *ast.HashMapLiteral:
		return e.mapLiteral(n, typ, env)
	case *ast.MatrixLiteral:
		return e.matrixLiteral(n, typ, env)
	default:
		return term{}, unsupported(node, fmt.Sprintf("expression %T", node))
	}
}

func (e *encoder) prefix(n *ast.PrefixExpression, typ *types.Type, env bindings) (term, error) {
	x, err := e.expression(n.Right, env)
	if err != nil {
		return term{}, err
	}
	if !types.Equal(x.typ, typ) {
		return term{}, unsupported(n, "prefix operand type")
	}
	if typ.Kind() == types.Never {
		return x, nil
	}
	base := types.ScalarBase(typ)
	switch n.Operator {
	case "!":
		if types.Equal(typ, types.Bool) {
			return e.result(typ, app("not", x.value), x.safe), nil
		}
	case "~":
		return e.complement(n, base, x)
	case "-":
		return e.negate(n, base, x)
	}
	return term{}, unsupported(n, "prefix operation")
}

func (e *encoder) complement(n ast.Node, base *types.Type, x term) (term, error) {
	if base.Kind() != types.Integer {
		return term{}, unsupported(n, "bitwise complement requires integer")
	}
	out := e.bitwise("~", base, x, term{safe: "true"})
	out.typ = x.typ
	return out, nil
}

func (e *encoder) negate(n ast.Node, base *types.Type, x term) (term, error) {
	if base.Kind() == types.Float {
		return e.result(x.typ, app("fp.neg", x.value), x.safe), nil
	}
	if base.Kind() != types.Integer || !base.Signed() {
		return term{}, unsupported(n, "prefix negation")
	}
	v := e.define("Int", app("-", x.value))
	return e.result(x.typ, v, all(x.safe, inRange(v, base))), nil
}

func (e *encoder) call(n *ast.CallExpression, typ *types.Type, env bindings) (term, error) {
	if e.checked.ConversionTarget(n) != nil {
		return e.conversion(n, typ, env)
	}
	if op, target := e.checked.TensorConstructor(n); target != nil {
		return e.tensorConstructor(n, op, env)
	}
	if field := e.callField(n); field != nil {
		return e.fieldCall(n, field, env)
	}
	return e.namedCall(n, typ, env)
}

func (e *encoder) conversion(n *ast.CallExpression, typ *types.Type, env bindings) (term, error) {
	nominalSource := len(n.Arguments) == 1 && e.nodeType(n.Arguments[0]).Kind() == types.Defined
	if typ.Kind() == types.Defined || nominalSource {
		return e.definedConversion(n, typ, env)
	}
	return e.numericConversion(n, typ, env)
}

func (e *encoder) namedCall(n *ast.CallExpression, typ *types.Type, env bindings) (term, error) {
	call := e.analysis.Calls[n]
	if call.Kind != semantic.BindingCall {
		return term{}, unsupported(n, "only direct calls to checked top-level functions are supported")
	}
	id := call.Binding
	binding := e.analysis.Bindings[id]
	if binding.Kind == semantic.BuiltinBinding && binding.Symbol.Name == "range" {
		return e.iteratorRange(n, env)
	}
	if binding.Kind == semantic.BuiltinBinding && tagName(binding.Symbol.Name) {
		return e.tag(n, binding.Symbol.Name, n.Arguments, typ, env)
	}
	if cb, local := env[id]; local && cb.typ.Kind() == types.Function {
		return e.callbackCall(n, cb.typ, env)
	}
	return e.directCall(n, e.functions[id], env)
}

func tagName(name string) bool {
	switch name {
	case "none", "some", "ok", "err":
		return true
	}
	return false
}

func (e *encoder) directCall(n *ast.CallExpression, fn function, env bindings) (term, error) {
	if fn.node == nil {
		return term{}, unsupported(n, "builtin, dynamic or local function call")
	}
	typ := e.nodeType(n)
	args, err := e.callArguments(n, env)
	if err != nil {
		return term{}, err
	}
	out, err := e.applySpecialized(n, fn, args)
	if err == nil && !types.Equal(out.typ, typ) {
		return term{}, unsupported(n, "call result type mismatch")
	}
	return out, err
}

func (e *encoder) callArguments(n *ast.CallExpression, env bindings) ([]term, error) {
	var args []term
	for _, arg := range n.Arguments {
		t, err := e.expression(arg, env)
		if err != nil {
			return nil, err
		}
		args = append(args, t)
	}
	return args, nil
}

// The cutoff value is immaterial on safe paths. It must still be well-sorted.
func cutoffValue(typ *types.Type) string {
	if definedScalar(typ) {
		typ = types.ScalarBase(typ)
	}
	switch typ.Kind() {
	case types.Boolean:
		return "false"
	case types.Float:
		if types.Equal(typ, types.F32) {
			return "(_ +zero 8 24)"
		}
		return "(_ +zero 11 53)"
	default:
		return "0"
	}
}
