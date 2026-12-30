package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"strconv"
)

func (e *encoder) tensorMap(n *ast.CallExpression, receiver term, t *types.Type, env bindings) (term, error) {
	if len(n.Arguments) != 1 {
		return term{}, unsupported(n, "sequence map requires one callback")
	}
	if e.localCallback(n.Arguments[0], env) != nil {
		return e.opaqueMap(n, receiver, t, env)
	}
	literal, ok := n.Arguments[0].(*ast.FunctionLiteral)
	if !ok {
		return term{}, unsupported(n, "sequence map requires a function literal")
	}
	fn := function{e.proofUnit, literal, e.nodeType(literal)}
	return e.mapLiteralBody(n, receiver, t, fn)
}

func (e *encoder) mapLiteralBody(n ast.Node, receiver term, t *types.Type, fn function) (term, error) {
	src, err := e.tensorInput(n, receiver)
	if err != nil {
		return term{}, err
	}
	count, _ := object.DenseElementCount(src.shape)
	if err := e.reserveTensor(count); err != nil {
		return term{}, err
	}
	values := make([]term, count)
	for i := range values {
		v, err := e.apply(fn, []term{src.at(i)})
		if err != nil {
			return term{}, err
		}
		values[i], err = e.widen(n, v, t.Arguments()[0])
		if err != nil {
			return term{}, err
		}
	}
	return e.tensorOutput(t, src.shape, values, receiver.safe), nil
}

func (e *encoder) nestedRows(n ast.Node, receiver term, t *types.Type) (term, error) {
	src, err := e.tensorInput(n, receiver)
	if err != nil {
		return term{}, err
	}
	rows, cols := src.shape[0], src.shape[1]
	if err := e.reserveTensor(rows); err != nil {
		return term{}, err
	}
	values := make([]term, rows)
	for i := range values {
		row := app("seq.extract", src.data, strconv.Itoa(i*cols), strconv.Itoa(cols))
		values[i] = term{row, "true", t.Arguments()[0]}
	}
	return e.tensorOutput(t, []int{rows}, values, receiver.safe), nil
}
