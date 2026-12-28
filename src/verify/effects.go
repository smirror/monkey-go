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
	return e.effectQuery(fn, opts, scope, effects.AssumePrintSuccess)
}

func (effects EffectContract) validate(fn function, opts Options) error {
	if effects == (EffectContract{}) || opts.Ensures == "" {
		return unsupported(fn.node, "select effects and an external postcondition")
	}
	if fn.node.Contract != nil || opts.MaxRecursionDepth != 0 {
		return unsupported(fn.node, "effect contracts exclude inline clauses and recursion")
	}
	if needsReturnControl(fn.node.Body) || hasPropagation(fn.node.Body) {
		return unsupported(fn.node, "effect contracts exclude early returns and propagation")
	}
	return nil
}

func (e *encoder) effectQuery(fn function, opts Options, scope effectScope, wantPrint bool) (Query, error) {
	args, inputs, err := e.declareInputs(scope.domain)
	if err != nil {
		return Query{}, err
	}
	pre, err := e.precondition(fn, opts, args)
	if err != nil {
		return Query{}, err
	}
	body, observations, err := e.effectBody(fn, scope, args, wantPrint)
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
	start   int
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
	return e.effectDomain(fn, capture, input)
}

func (e *encoder) effectCapture(fn function, name string) (semantic.BindingID, error) {
	if name == "" {
		return 0, nil
	}
	b, ok := e.analysis.Next.Lookup(name)
	if !ok || b.Kind != semantic.GlobalBinding {
		return 0, unsupported(fn.node, "expected a visible top-level capture: "+name)
	}
	frame := e.analysis.Frames[e.analysis.Functions[fn.node]]
	if frame == nil || !frame.Captures[b.ID].ByCell {
		return 0, unsupported(fn.node, "not captured by cell: "+name)
	}
	if !b.Mutable || !effectScalar(e.bindingType(b.ID)) {
		return 0, unsupported(fn.node, "expected a mutable integer or Bool: "+name)
	}
	return b.ID, nil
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
	scope := effectScope{capture: capture}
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
		scope.start = 1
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
	if e.checked.ConversionTarget(call) != nil {
		return nil
	}
	id, ok := call.Function.(*ast.Identifier)
	if !ok {
		return nil
	}
	ref := e.analysis.References[id]
	if ref.Access != semantic.BuiltinAccess || e.analysis.Bindings[ref.Binding].Symbol.Name != name {
		return nil
	}
	return call
}

func (e *encoder) effectBody(fn function, scope effectScope, args []term, wantPrint bool) (term, []term, error) {
	env := make(bindings)
	for i, id := range scope.ids {
		env[id] = args[i]
	}
	e.active[fn.node] = 1
	defer delete(e.active, fn.node)

	block := *fn.node.Body
	block.Statements = block.Statements[scope.start:]
	var printed term
	var err error
	if wantPrint {
		printed, err = e.throughPrint(&block, env)
		if err != nil {
			return term{}, nil, err
		}
	}
	last, err := e.effectTail(&block, env)
	if err != nil {
		return term{}, nil, err
	}
	var observations []term
	if scope.capture != 0 {
		observations = append(observations, env[scope.capture])
	}
	if wantPrint {
		last.safe = all(printed.safe, last.safe)
		observations = append(observations, printed)
	}
	body, err := e.widen(fn.node, last, fn.typ.Arguments()[0])
	return body, observations, err
}

// Only a final print can leave an empty tail, with Unit as the result.
func (e *encoder) effectTail(block *ast.BlockStatement, env bindings) (term, error) {
	if len(block.Statements) == 0 {
		return controlUnit("true"), nil
	}
	return e.block(block, env, true, true)
}

// Consume the prefix of a private block copy and snapshot the argument at
// the write, not at function exit. All other statements, including nested
// or additional I/O, go through the ordinary rejecting encoder.
func (e *encoder) throughPrint(block *ast.BlockStatement, env bindings) (term, error) {
	for i, stmt := range block.Statements {
		expr, ok := stmt.(*ast.ExpressionStatement)
		if !ok {
			continue
		}
		call := e.effectBuiltin(expr.Expression, "print", 1)
		if call == nil {
			continue
		}
		prefix := *block
		prefix.Statements = block.Statements[:i]
		block.Statements = block.Statements[i+1:]
		before, err := e.block(&prefix, env, false, true)
		if err != nil {
			return term{}, err
		}
		value, err := e.expression(call.Arguments[0], env)
		if err != nil {
			return term{}, err
		}
		if !effectScalar(value.typ) && value.typ.Kind() != types.String {
			return term{}, unsupported(call, "print contract requires an integer, Bool or String")
		}
		value.safe = all(before.safe, value.safe)
		return value, nil
	}
	return term{}, unsupported(block, "expected one standalone builtin print(value)")
}
