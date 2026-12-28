package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (e *encoder) functionBlock(block *ast.BlockStatement, result *types.Type, env bindings) (term, error) {
	if needsControl(block) {
		return e.structuredFunction(block, result, env)
	}
	return e.block(block, env, true, true)
}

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
	l, dst := e.layouts[operand.typ.ID()], e.layouts[result.ID()]
	ok, payload, failure := "false", "true", term{typ: result, safe: "true"}
	switch operand.typ.Kind() {
	case types.None:
		if result.Kind() != types.Option || t.Kind() != types.Never {
			return term{}, unsupported(n, "None propagation type")
		}
		failure.value = dst.ctor(0)
	case types.Option:
		if result.Kind() != types.Option || !types.Equal(t, operand.typ.Arguments()[0]) {
			return term{}, unsupported(n, "Option propagation type")
		}
		ok = l.test(1, operand.value)
		payload = l.field(1, 0, operand.value)
		failure.value = dst.ctor(0)
	case types.Result:
		args := operand.typ.Arguments()
		if result.Kind() != types.Result || !types.Equal(t, args[0]) {
			return term{}, unsupported(n, "Result propagation type")
		}
		ok = l.test(0, operand.value)
		payload = l.field(0, 0, operand.value)
		if args[1].Kind() == types.Never {
			// There is no legal Err value for this operand.
			failure.value, failure.safe = e.placeholder(result), "false"
		} else {
			errValue, err := e.widen(n, term{l.field(1, 0, operand.value), "true", args[1]}, result.Arguments()[1])
			if err != nil {
				return term{}, err
			}
			failure.value = dst.construct(1, []string{errValue.value})
			failure.safe = errValue.safe
		}
	default:
		return term{}, unsupported(n, "propagation requires Option or Result")
	}
	// A recoverable failure is an ordinary return, not an unsafe path.
	e.step(e.flow, app("not", ok), controlOutcome{value: failure, signal: "1", returned: failure.value})
	return term{payload, "true", t}, nil
}
