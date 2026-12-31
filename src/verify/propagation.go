package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (e *encoder) propagate(n *ast.PropagateExpression, t *types.Type, env bindings) (term, error) {
	result := e.controlResult
	if e.flow == nil || result == nil {
		return term{}, unsupported(n, "propagation outside a function")
	}
	operand, err := e.expression(n.Operand, env)
	if err != nil {
		return term{}, err
	}
	if operand.typ.Kind() == types.Never && t.Kind() == types.Never {
		return operand, nil
	}
	if operand.typ.Kind() == types.Result {
		return e.propagateResult(n, operand, t)
	}
	return e.propagateOption(n, operand, t)
}

func (e *encoder) propagateOption(n ast.Node, operand term, t *types.Type) (term, error) {
	result := e.controlResult
	if result.Kind() != types.Option {
		return term{}, unsupported(n, "Option propagation type")
	}
	failure := term{e.layouts[result.ID()].ctor(0), "true", result}
	if operand.typ.Kind() == types.None && t.Kind() == types.Never {
		return e.unwrap("false", "true", t, failure), nil
	}
	if operand.typ.Kind() != types.Option || !types.Equal(t, operand.typ.Arguments()[0]) {
		return term{}, unsupported(n, "Option propagation type")
	}
	l := e.layouts[operand.typ.ID()]
	return e.unwrap(l.test(1, operand.value), l.field(1, 0, operand.value), t, failure), nil
}

func (e *encoder) propagateResult(n ast.Node, operand term, t *types.Type) (term, error) {
	result := e.controlResult
	args := operand.typ.Arguments()
	if result.Kind() != types.Result || !types.Equal(t, args[0]) {
		return term{}, unsupported(n, "Result propagation type")
	}
	l := e.layouts[operand.typ.ID()]
	// There is no legal Err when the error payload is Never.
	failure := term{e.placeholder(result), "false", result}
	if args[1].Kind() != types.Never {
		errValue, err := e.widen(n, term{l.field(1, 0, operand.value), "true", args[1]}, result.Arguments()[1])
		if err != nil {
			return term{}, err
		}
		failure.value = e.layouts[result.ID()].construct(1, []string{errValue.value})
		failure.safe = errValue.safe
	}
	return e.unwrap(l.test(0, operand.value), l.field(0, 0, operand.value), t, failure), nil
}

func (e *encoder) unwrap(ok, payload string, t *types.Type, failure term) term {
	// A recoverable failure is an ordinary return, not an unsafe path.
	e.step(e.flow, app("not", ok), controlOutcome{value: failure, signal: "1", returned: failure.value})
	return term{payload, "true", t}
}
