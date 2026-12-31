package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// Only statically identified declarations are callable. In particular, the
// identity token of a function parameter is never evidence about its body.
type arrayCallback struct {
	node       *ast.CallExpression
	result     *types.Type
	filter     bool
	apply      callbackBody
	conversion bool
}

func isTransformMethod(name string) bool {
	return name == "map" || name == "filter"
}

func (e *encoder) transformCallback(n *ast.CallExpression, r term, env bindings) (term, error) {
	filter := e.callField(n).Name.Literal == "filter"
	if filter {
		if r.typ.Kind() != types.Array {
			return term{}, unsupported(n, "filter requires Array")
		}
	} else if r.typ.Kind() != types.Array || e.localCallback(n.Arguments[0], env) != nil {
		return e.tensorMap(n, r, e.nodeType(n), env)
	}
	cb := arrayCallback{node: n, result: e.nodeType(n), filter: filter}
	return e.applyArrayCallback(cb, r, env)
}

func (e *encoder) applyArrayCallback(cb arrayCallback, r term, env bindings) (term, error) {
	apply, err := e.resolveCallback(&cb, env)
	if err != nil {
		return term{}, err
	}
	cb.apply = apply
	if shape, known := e.knownShapes[r.value]; known {
		return e.expandArrayCallback(cb, r, shape[0])
	}
	return e.symbolicArrayCallback(cb, r)
}

func (cb arrayCallback) invoke(e *encoder, item term) (term, error) {
	v, err := cb.apply(item)
	if err != nil {
		return term{}, err
	}
	target := cb.result.Arguments()[0]
	if cb.filter {
		target = types.Bool
	}
	return e.widen(cb.node, v, target)
}

type callbackBody = func(term) (term, error)

func (e *encoder) resolveCallback(cb *arrayCallback, env bindings) (callbackBody, error) {
	n := cb.node
	expr := n.Arguments[0]
	t := e.nodeType(expr)
	if t.Kind() != types.Function || len(t.Parameters()) != 1 {
		return nil, unsupported(expr, "expected a checked unary Array callback")
	}
	if id, ok := expr.(*ast.Identifier); ok {
		binding := e.analysis.References[id].Binding
		if fn, known := e.functions[binding]; known {
			return e.namedCallback(n, fn, t)
		}
		if decl := e.callbacks[binding]; decl != nil {
			expr = decl
		}
	}
	if literal, ok := expr.(*ast.FunctionLiteral); ok {
		return e.literalCallback(literal, t, env)
	}
	if e.conversionCallback(expr) {
		cb.conversion = true
		return func(item term) (term, error) { return e.convertArrayItem(expr, item, t.Arguments()[0]) }, nil
	}
	return nil, unsupported(expr, "unknown Array callback: expected a function literal, checked declaration or conversion")
}

func (e *encoder) namedCallback(n *ast.CallExpression, fn function, t *types.Type) (callbackBody, error) {
	if fn.typ.Kind() == types.Quantified {
		return func(item term) (term, error) { return e.applyInstance(n, fn, t, []term{item}) }, nil
	}
	return e.literalCallback(fn.node, fn.typ, nil)
}

func (e *encoder) callbackCaptures(lit *ast.FunctionLiteral, env bindings) (bindings, error) {
	captures := make(bindings)
	frame := e.analysis.Frames[e.analysis.Functions[lit]]
	for id, capture := range frame.Captures {
		value, local := env[id]
		switch {
		case e.analysis.Bindings[id].Mutable:
			return nil, unsupported(lit, "mutable Array callback capture")
		case !local:
			// Nonlocals are resolved separately, not copied from the caller.
			continue
		case capture.ByCell:
			return nil, unsupported(lit, "Array callback requires immutable value captures")
		default:
			captures[id] = value
		}
	}
	return captures, nil
}

func (e *encoder) literalCallback(lit *ast.FunctionLiteral, t *types.Type, env bindings) (callbackBody, error) {
	captures, err := e.callbackCaptures(lit, env)
	if err != nil {
		return nil, err
	}
	// Collection calls supply an already evaluated value even for a lazy
	// parameter. This does not change the semantics of ordinary calls.
	params := t.Parameters()
	params[0].ByName = false
	signature, err := types.Callable(params, t.Arguments()[0])
	if err != nil {
		return nil, unsupported(lit, err.Error())
	}
	fn := function{e.proofUnit, lit, signature}
	return func(item term) (term, error) { return e.applyWithBindings(fn, []term{item}, captures) }, nil
}

// Top-level immutable function declarations also remain ordinary direct
// callees. A prelude conversion alias is only resolved at a callback site.
func (e *proofUnit) collectCallable(binding *ast.Identifier, expr ast.Expression) {
	id := e.analysis.Declarations[binding]
	if id == 0 {
		return
	}
	if fn, ok := expr.(*ast.FunctionLiteral); ok {
		e.functions[id] = function{e, fn, e.analysis.BindingTypes[id]}
	} else if e.conversionCallback(expr) {
		e.callbacks[id] = expr
	}
}

func (e *proofUnit) conversionCallback(expr ast.Expression) bool {
	id, ok := expr.(*ast.Identifier)
	if !ok {
		return false
	}
	b := e.analysis.Bindings[e.analysis.References[id].Binding]
	if b.Kind != semantic.BuiltinBinding {
		return false
	}
	switch b.Symbol.Name {
	case "int", "float", "string":
		return true
	}
	return false
}

// A non-tail immutable callback declaration has no runtime work other
// than capturing values. Keep the syntax by resolved ID, never as a term
// that could escape, be compared by identity or be called indirectly.
func (e *encoder) localArrayCallback(decl *ast.LetStatement, block *ast.BlockStatement) bool {
	if decl.Constant || decl.Mutable {
		return false
	}
	if block.Statements[len(block.Statements)-1] == decl {
		return false
	}
	if !e.isCallbackValue(decl.Value) {
		return false
	}
	id := e.analysis.Declarations[decl.Name]
	if id == 0 {
		return false
	}
	ast.Rewrite(block, func(node ast.Node) (ast.Node, bool) {
		if call, ok := node.(*ast.CallExpression); ok && e.arrayCallbackID(call) == id {
			e.callbacks[id] = decl.Value
		}
		return node, e.callbacks[id] == nil
	})
	return e.callbacks[id] != nil
}

func (e *encoder) isCallbackValue(expr ast.Expression) bool {
	_, literal := expr.(*ast.FunctionLiteral)
	return literal || e.conversionCallback(expr)
}

func (e *encoder) arrayCallbackID(call *ast.CallExpression) semantic.BindingID {
	field := e.callField(call)
	if field == nil || len(call.Arguments) != 1 {
		return 0
	}
	if !isTransformMethod(field.Name.Literal) {
		return 0
	}
	id, _ := call.Arguments[0].(*ast.Identifier)
	return e.analysis.References[id].Binding
}
