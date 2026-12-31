package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
	"slices"
)

// EffectContract selects the exact effects of one invocation. Unselected
// effects retain Build's rejection rules. No source or host I/O is executed.
type EffectContract struct {
	Capture            string // visible mutable top-level integer or Bool captured by the target
	Input              bool   // first statement binds the arbitrary Result of one input()
	AssumePrintSuccess bool   // one standalone print(value); the host write must succeed
}

// BuildWithEffects extends the external Requires arguments with the initial
// capture and input response. Ensures is required and receives those same
// arguments, then the final capture, printed argument and function result.
// Omit slots for unselected effects. Only the target gets the effect bindings;
// callees and predicates use the ordinary verifier in fresh environments.
func BuildWithEffects(checked *typecheck.Result, opts Options, effects EffectContract) (Query, error) {
	e, err := newEncoder(checked, opts, nil)
	if err != nil {
		return Query{}, err
	}
	fn, err := e.lookup(opts.Function)
	if err != nil {
		return Query{}, err
	}
	if err := effects.validate(fn, opts); err != nil {
		return Query{}, err
	}
	scope, err := e.resolveEffects(fn, effects)
	if err != nil {
		return Query{}, err
	}
	return e.effectQuery(fn, opts, scope)
}

func (effects EffectContract) validate(fn function, opts Options) error {
	if effects == (EffectContract{}) || opts.Ensures == "" {
		return unsupported(fn.node, "select effects and an external postcondition")
	}
	if fn.node.Contract != nil || opts.MaxRecursionDepth != 0 {
		return unsupported(fn.node, "effect contracts exclude inline clauses and recursion")
	}
	if hasEffectExit(fn.node.Body) {
		return unsupported(fn.node, "effect contracts exclude early returns and propagation")
	}
	return nil
}

// A return can bypass an observation. Only the outermost final value return
// is allowed; its expression must still be checked for nested exits and ?.
func hasEffectExit(body *ast.BlockStatement) bool {
	var tail *ast.ReturnStatement
	if n := len(body.Statements); n > 0 {
		tail, _ = body.Statements[n-1].(*ast.ReturnStatement)
	}
	found := false
	ast.Rewrite(body, func(node ast.Node) (ast.Node, bool) {
		switch n := node.(type) {
		case *ast.FunctionLiteral, *ast.MacroLiteral:
			return node, false // separate return boundary
		case *ast.ReturnStatement:
			found = found || n != tail || n.ReturnValue == nil
		case *ast.PropagateExpression:
			found = true
		}
		return node, !found
	})
	return found
}

func (e *encoder) effectQuery(fn function, opts Options, scope effectScope) (Query, error) {
	args, inputs, err := e.declareInputs(scope.domain)
	if err != nil {
		return Query{}, err
	}
	pre, err := e.precondition(fn, opts, args)
	if err != nil {
		return Query{}, err
	}
	body, observations, err := e.effectBody(fn, scope, args)
	if err != nil {
		return Query{}, err
	}
	post, err := e.postcondition(fn, opts, append(args, observations...), body)
	if err != nil {
		return Query{}, err
	}
	bad := app("or", app("not", pre.safe), all(pre.value, app("not", all(body.safe, post.safe, post.value))))
	return e.query(bad, inputs), nil
}

// Extend only the input signature, keeping the original checked AST and
// declaration identities for execution. Reuse the normal input validity guards.
type effectScope struct {
	domain  function
	ids     []semantic.BindingID
	capture semantic.BindingID
	tail    ast.BlockStatement
	print   *effectPrint
}

// A selected print divides the target into two blocks sharing one environment.
type effectPrint struct {
	prefix ast.BlockStatement
	call   *ast.CallExpression
}

func (e *encoder) resolveEffects(fn function, effects EffectContract) (effectScope, error) {
	if fn.typ.Kind() != types.Function || len(fn.node.Body.Statements) == 0 {
		return effectScope{}, unsupported(fn.node, "expected a monomorphic nonempty effect target")
	}
	capture, err := e.effectCapture(fn, effects.Capture)
	if err != nil {
		return effectScope{}, err
	}
	var input semantic.BindingID
	if effects.Input {
		input, err = e.effectInput(fn.node.Body)
		if err != nil {
			return effectScope{}, err
		}
	}
	scope, err := e.effectDomain(fn, capture, input)
	if err != nil {
		return effectScope{}, err
	}
	if effects.AssumePrintSuccess {
		scope.print, err = e.splitEffectPrint(&scope.tail)
	}
	return scope, err
}

func (e *encoder) effectCapture(fn function, name string) (semantic.BindingID, error) {
	if name == "" {
		return 0, nil
	}
	b, ok := e.analysis.Next.Lookup(name)
	if !ok || b.Kind != semantic.GlobalBinding {
		return 0, unsupported(fn.node, "expected a visible top-level capture: "+name)
	}
	if !e.capturesMutableCell(fn, b) {
		return 0, unsupported(fn.node, "not captured by mutable cell: "+name)
	}
	if !effectScalar(e.bindingType(b.ID)) {
		return 0, unsupported(fn.node, "expected a captured integer or Bool: "+name)
	}
	return b.ID, nil
}

// A recursive function can also be captured by cell without being mutable.
func (e *encoder) capturesMutableCell(fn function, b semantic.Binding) bool {
	frame := e.analysis.Frames[e.analysis.Functions[fn.node]]
	if frame == nil {
		return false
	}
	return b.Mutable && frame.Captures[b.ID].ByCell
}

func effectScalar(t *types.Type) bool {
	return t.Kind() == types.Integer || t.Kind() == types.Boolean
}

func (e *encoder) effectInput(block *ast.BlockStatement) (semantic.BindingID, error) {
	decl, ok := block.Statements[0].(*ast.LetStatement)
	if !ok || len(block.Statements) == 1 {
		return 0, unsupported(block, "input contract requires initial let name = input() followed by a body")
	}
	if decl.Mutable || decl.Constant {
		return 0, unsupported(decl, "input requires an immutable let binding")
	}
	if e.effectBuiltin(decl.Value, "input", 0) == nil {
		return 0, unsupported(decl, "expected builtin input() without a prompt")
	}
	id := e.analysis.Declarations[decl.Name]
	if id == 0 || !types.Equal(e.bindingType(id), e.nodeType(decl.Value)) {
		return 0, unsupported(decl, "input result must be bound without widening")
	}
	return id, nil
}

func (e *encoder) effectDomain(fn function, capture, input semantic.BindingID) (effectScope, error) {
	scope := effectScope{capture: capture, tail: *fn.node.Body}
	params := fn.typ.Parameters()
	names := slices.Clone(fn.node.Parameters)
	for _, p := range names {
		id := e.analysis.Declarations[p]
		if id == 0 {
			return effectScope{}, unsupported(p, "missing resolved parameter")
		}
		scope.ids = append(scope.ids, id)
	}
	add := func(id semantic.BindingID, name string) {
		scope.ids = append(scope.ids, id)
		names = append(names, &ast.Identifier{Value: name})
		params = append(params, types.Parameter{Type: e.bindingType(id)})
	}
	if capture != 0 {
		add(capture, "before:"+e.analysis.Bindings[capture].Symbol.Name)
	}
	if input != 0 {
		add(input, "input()")
		scope.tail.Statements = scope.tail.Statements[1:]
	}
	typ, err := types.Callable(params, fn.typ.Arguments()[0])
	if err != nil {
		return effectScope{}, err
	}
	scope.domain = function{fn.unit, &ast.FunctionLiteral{Parameters: names}, typ}
	return scope, nil
}

func (e *encoder) effectBuiltin(expr ast.Expression, name string, arity int) *ast.CallExpression {
	call, ok := expr.(*ast.CallExpression)
	if !ok || len(call.Arguments) != arity {
		return nil
	}
	if e.checked.ConversionTarget(call) != nil || !e.isEffectBuiltin(call.Function, name) {
		return nil
	}
	return call
}

func (e *encoder) isEffectBuiltin(fn ast.Expression, name string) bool {
	id, ok := fn.(*ast.Identifier)
	if !ok {
		return false
	}
	ref := e.analysis.References[id]
	return ref.Access == semantic.BuiltinAccess && e.analysis.Bindings[ref.Binding].Symbol.Name == name
}

// Split a private block copy at the first standalone print. Nested and
// additional I/O remain in the blocks for the ordinary encoder to reject.
func (e *encoder) splitEffectPrint(tail *ast.BlockStatement) (*effectPrint, error) {
	for i, stmt := range tail.Statements {
		expr, ok := stmt.(*ast.ExpressionStatement)
		if !ok || expr.Deferred {
			continue
		}
		call := e.effectBuiltin(expr.Expression, "print", 1)
		if call == nil {
			continue
		}
		prefix := *tail
		prefix.Statements = tail.Statements[:i]
		tail.Statements = tail.Statements[i+1:]
		return &effectPrint{prefix: prefix, call: call}, nil
	}
	return nil, unsupported(tail, "expected one standalone builtin print(value)")
}

func (scope effectScope) bind(args []term) bindings {
	env := make(bindings, len(scope.ids))
	for i, id := range scope.ids {
		env[id] = args[i]
	}
	return env
}

// Preserve the external postcondition order, even when the print precedes
// the final assignment to the captured binding.
func (scope effectScope) observations(env bindings, printed term) []term {
	var values []term
	if scope.capture != 0 {
		values = append(values, env[scope.capture])
	}
	if scope.print != nil {
		values = append(values, printed)
	}
	return values
}

func (e *encoder) effectBody(fn function, scope effectScope, args []term) (term, []term, error) {
	env := scope.bind(args)
	e.active[fn.node] = 1
	defer delete(e.active, fn.node)

	var printed term
	var err error
	if scope.print != nil {
		printed, err = e.throughPrint(scope.print, env)
		if err != nil {
			return term{}, nil, err
		}
	}
	// The tail owns the return boundary. An empty tail after print yields Unit.
	previous := e.controlResult
	e.controlResult = fn.typ.Arguments()[0]
	defer func() { e.controlResult = previous }()
	body, err := e.structuredFunction(&scope.tail, e.controlResult, env)
	if err != nil {
		return term{}, nil, err
	}
	if scope.print != nil {
		body.safe = all(printed.safe, body.safe)
	}
	return body, scope.observations(env, printed), nil
}

// Snapshot the argument at the write, not at function exit.
func (e *encoder) throughPrint(site *effectPrint, env bindings) (term, error) {
	before, err := e.controlBlock(&site.prefix, env)
	if err != nil {
		return term{}, err
	}
	value, err := e.expression(site.call.Arguments[0], env)
	if err != nil {
		return term{}, err
	}
	if !effectScalar(value.typ) && value.typ.Kind() != types.String {
		return term{}, unsupported(site.call, "print contract requires an integer, Bool or String")
	}
	value.safe = all(before.value.safe, normalSignal(before.signal), value.safe)
	return value, nil
}
