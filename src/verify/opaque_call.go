package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"slices"
)

// Like a recursion cutoff, reaching an unknown body fails safety even if
// its return value is ignored. A signature says nothing about effects,
// termination, or failures. Only unreachable invocations can verify.
func (e *encoder) opaqueCall(t *types.Type) term {
	return term{e.placeholder(t), "false", t}
}

func (e *encoder) localCallback(expr ast.Expression, env bindings) *types.Type {
	id, ok := expr.(*ast.Identifier)
	if !ok {
		return nil
	}
	cb, local := env[e.analysis.References[id].Binding]
	if !local || cb.typ.Kind() != types.Function {
		return nil
	}
	return cb.typ
}

func (e *encoder) callbackCall(n *ast.CallExpression, fn *types.Type, env bindings) (term, error) {
	if slices.ContainsFunc(fn.Parameters(), func(p types.Parameter) bool { return p.ByName }) {
		return term{}, unsupported(n, "unknown callback requires eager parameters")
	}
	if _, err := e.expression(n.Function, env); err != nil {
		return term{}, err
	}
	// An eager argument may propagate a tagged failure before the call.
	for _, arg := range n.Arguments {
		if _, err := e.expression(arg, env); err != nil {
			return term{}, err
		}
	}
	return e.opaqueCall(e.nodeType(n)), nil
}

// An empty dense map evaluates the callback expression but never enters
// its body. The output keeps the shape, possibly with a new element sort.
func (e *encoder) opaqueMap(n *ast.CallExpression, receiver term, t *types.Type, env bindings) (term, error) {
	switch receiver.typ.Kind() {
	case types.Array, types.Matrix, types.Tensor:
	default:
		return term{}, unsupported(n, "operation requires a dense sequence")
	}
	if t.Kind() != receiver.typ.Kind() {
		return term{}, unsupported(n, "map requires a dense result")
	}
	cb, err := e.expression(n.Arguments[0], env)
	if err != nil {
		return term{}, err
	}
	m := e.sequenceLayout(receiver)
	array, _ := types.Apply(types.Array, t.Arguments()[0])
	data := app("as seq.empty", e.sort(array))
	safe := all(receiver.safe, cb.safe, app("=", app("seq.len", m.data), "0"))
	return e.sameShape(e.result(t, e.packSequence(t, m.shape, data), safe), receiver), nil
}
