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
	if effects == (EffectContract{}) || opts.Ensures == "" {
		return Query{}, unsupported(fn.node, "select effects and an external postcondition")
	}
	if fn.node.Contract != nil || opts.MaxRecursionDepth != 0 || needsReturnControl(fn.node.Body) || hasPropagation(fn.node.Body) {
		return Query{}, unsupported(fn.node, "effect contracts exclude inline clauses, recursion, early returns and propagation")
	}
	scope, err := e.resolveEffects(fn, effects)
	if err != nil {
		return Query{}, err
	}
	args, inputs, err := e.declareInputs(scope.domain)
	if err != nil {
		return Query{}, err
	}
	pre, err := e.precondition(fn, opts, args)
	if err != nil {
		return Query{}, err
	}
	body, observations, err := e.effectBody(fn, scope, args, effects.AssumePrintSuccess)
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
	var scope effectScope
	if fn.typ.Kind() != types.Function || len(fn.node.Body.Statements) == 0 {
		return scope, unsupported(fn.node, "expected a monomorphic nonempty effect target")
	}
	params := fn.typ.Parameters()
	names := slices.Clone(fn.node.Parameters)
	for _, p := range names {
		id := e.analysis.Declarations[p]
		if id == 0 {
			return scope, unsupported(p, "missing resolved parameter")
		}
		scope.ids = append(scope.ids, id)
	}
	add := func(id semantic.BindingID, name string) {
		scope.ids = append(scope.ids, id)
		names = append(names, &ast.Identifier{Value: name})
		params = append(params, types.Parameter{Type: e.bindingType(id)})
	}
	if effects.Capture != "" {
		b, ok := e.analysis.Next.Lookup(effects.Capture)
		frame := e.analysis.Frames[e.analysis.Functions[fn.node]]
		kind := e.bindingType(b.ID).Kind()
		if !ok || b.Kind != semantic.GlobalBinding || !b.Mutable || frame == nil ||
			!frame.Captures[b.ID].ByCell || (kind != types.Integer && kind != types.Boolean) {
			return scope, unsupported(fn.node, "expected a captured mutable top-level integer or Bool: "+effects.Capture)
		}
		scope.capture = b.ID
		add(b.ID, "before:"+effects.Capture)
	}
	if effects.Input {
		decl, ok := fn.node.Body.Statements[0].(*ast.LetStatement)
		if !ok || decl.Mutable || decl.Constant || len(fn.node.Body.Statements) == 1 ||
			e.effectBuiltin(decl.Value, "input", 0) == nil {
			return scope, unsupported(fn.node, "input contract requires initial let name = input() followed by a body")
		}
		id := e.analysis.Declarations[decl.Name]
		if id == 0 || !types.Equal(e.bindingType(id), e.nodeType(decl.Value)) {
			return scope, unsupported(decl, "input result must be bound without widening")
		}
		add(id, "input()")
		scope.start = 1
	}
	typ, err := types.Callable(params, fn.typ.Arguments()[0])
	if err != nil {
		return scope, err
	}
	scope.domain = function{fn.unit, &ast.FunctionLiteral{Parameters: names}, typ}
	return scope, nil
}

func (e *encoder) effectBuiltin(expr ast.Expression, name string, arity int) *ast.CallExpression {
	call, ok := expr.(*ast.CallExpression)
	if !ok || len(call.Arguments) != arity || e.checked.ConversionTarget(call) != nil {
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
	// A final print returns Unit. Otherwise encode the remaining statements
	// with the updated bindings, including any final value return.
	last := controlUnit("true")
	if len(block.Statements) != 0 {
		last, err = e.block(&block, env, true, true)
		if err != nil {
			return term{}, nil, err
		}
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
		switch value.typ.Kind() {
		case types.Integer, types.Boolean, types.String:
			value.safe = all(before.safe, value.safe)
			return value, nil
		default:
			return term{}, unsupported(call, "print contract requires an integer, Bool or String")
		}
	}
	return term{}, unsupported(block, "expected one standalone builtin print(value)")
}
