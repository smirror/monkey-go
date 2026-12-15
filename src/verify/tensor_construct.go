package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
	"strconv"
)

func (e *encoder) tensorConstructor(n *ast.CallExpression, op string, env bindings) (term, error) {
	arg, err := e.expression(n.Arguments[0], env)
	if err != nil {
		return term{}, err
	}
	target := e.nodeType(n)
	if op == "zeros" {
		return e.tensorZeros(target, arg)
	}
	fixed := target.Arguments()[0]
	rank, _ := fixed.SequenceRank()
	m := e.sequenceLayout(arg)
	packed := e.packSequence(fixed, m.shape, m.data)
	return e.lookupValue(n, target, fixed, app("=", m.rank, strconv.Itoa(rank)), packed, arg.safe, true)
}

func (e *encoder) tensorVolume(shape string) string {
	e.declareTensorFunctions()
	return e.define("Int", app("volume", shape, app("seq.len", shape)))
}

func (e *encoder) tensorZeros(target *types.Type, shape term) (term, error) {
	count := e.tensorVolume(shape.value)
	safe := e.define("Bool", all(shape.safe, app(">=", count, "0"), app("<=", count, strconv.Itoa(sequence.MaxDenseElements))))
	element := target.Arguments()[0]
	array, _ := types.Apply(types.Array, element)
	data := e.placeholder(array)
	// Constrain a fresh data sequence. Invalid shapes must stay satisfiable
	// as counterexamples, so use an empty placeholder on unsafe paths.
	fmt.Fprintf(&e.out, "(assert %s)\n", app("=", app("seq.len", data), app("ite", safe, count, "0")))
	zeros, err := e.quantifiedIndex(data, func(i string) (string, error) {
		return app("=", app("seq.nth", data, i), cutoffValue(element)), nil
	})
	if err != nil {
		return term{}, err
	}
	fmt.Fprintf(&e.out, "(assert %s)\n", zeros)
	return e.result(target, e.packSequence(target, shape.value, data), safe), nil
}

func (e *encoder) tensorReshape(receiver, shape term, t *types.Type) (term, error) {
	m := e.sequenceLayout(receiver)
	count := e.tensorVolume(shape.value)
	success := app("=", count, app("seq.len", m.data))
	out := e.packSequence(t.Arguments()[0], shape.value, m.data)
	reason, err := e.shapeError(count, "tensor shape mismatch or overflow")
	if err != nil {
		return term{}, err
	}
	value := e.sequenceResult(t, success, out, reason)
	return e.result(t, value, all(receiver.safe, shape.safe)), nil
}

func (e *encoder) sequenceResult(t *types.Type, success, value, reason string) string {
	layout := e.layouts[t.ID()]
	return app("ite", success, layout.construct(0, []string{value}), layout.construct(1, []string{reason}))
}

func (e *encoder) shapeError(count, reason string) (string, error) {
	invalid, err := e.message("invalid tensor dimension")
	if err != nil {
		return "", err
	}
	failure, err := e.message(reason)
	if err != nil {
		return "", err
	}
	return app("ite", app("<", count, "0"), invalid, failure), nil
}

func (e *encoder) message(s string) (string, error) {
	text, err := e.textLiteral(&ast.StringLiteral{Value: s}, types.Text)
	return text.value, err
}
