package verify

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
	"strconv"
)

// Match the checker's literal-position rule, not general constant folding:
// computed positions have the union-of-elements-or-None result type.
func tupleLiteralPosition(n ast.Expression) (int64, bool) {
	switch x := n.(type) {
	case *ast.IntegerLiteral:
		return x.Value, true
	case *ast.PrefixExpression:
		v, ok := x.Right.(*ast.IntegerLiteral)
		if ok && x.Operator == "-" {
			return -v.Value, true
		}
	}
	return 0, false
}

func tuplePayload(t *types.Type, index ast.Expression) (*types.Type, error) {
	elements := t.Arguments()
	if p, known := tupleLiteralPosition(index); known {
		if i, ok := sequence.Position(len(elements), p); ok {
			return elements[i], nil
		}
		return types.NeverType, nil
	}
	if len(elements) == 0 {
		return types.NeverType, nil
	}
	return types.Join(elements...)
}

func (e *encoder) absentRead(n ast.Node, t *types.Type) (term, error) {
	if err := e.register(types.NoneType); err != nil {
		return term{}, err
	}
	return e.widen(n, term{e.layouts[types.NoneType.ID()].ctor(0), "true", types.NoneType}, t)
}

// A Tuple lookup selects the checked field's actual descriptor before
// widening. No cast through a common scalar sort and no forced tag erasure.
func (e *encoder) tupleLookup(n ast.Node, r term, syntax ast.Expression, index term, t *types.Type, explicit bool) (term, error) {
	if !types.Equal(index.typ, types.I64) {
		return term{}, unsupported(n, "tuple coordinate must be i64")
	}
	read := tupleRead{node: n, receiver: r, target: t, explicit: explicit}
	if explicit && t.Kind() != types.Option {
		return term{}, unsupported(n, "tuple get result")
	}
	if i, known := tupleLiteralPosition(syntax); known {
		return e.fixedTupleRead(read, i, index.safe)
	}
	return e.dynamicTupleRead(read, index)
}

type tupleRead struct {
	node     ast.Node
	receiver term
	target   *types.Type
	explicit bool
}

func (e *encoder) tupleMiss(r tupleRead) (term, error) {
	if r.explicit {
		return term{e.layouts[r.target.ID()].ctor(0), "true", r.target}, nil
	}
	return e.absentRead(r.node, r.target)
}

func (e *encoder) tupleItem(r tupleRead, pos int) (term, error) {
	v := r.receiver
	l := e.layouts[v.typ.ID()]
	item := term{l.field(0, pos, v.value), "true", v.typ.Arguments()[pos]}
	if !r.explicit {
		return e.widen(r.node, item, r.target)
	}
	item, err := e.widen(r.node, item, r.target.Arguments()[0])
	if err != nil {
		return term{}, err
	}
	return term{e.layouts[r.target.ID()].construct(1, []string{item.value}), item.safe, r.target}, nil
}

func (e *encoder) fixedTupleRead(r tupleRead, i int64, safe string) (term, error) {
	pos, ok := sequence.Position(len(r.receiver.typ.Arguments()), i)
	expected := types.NeverType
	if ok {
		expected = r.receiver.typ.Arguments()[pos]
	}
	if r.explicit && !types.Equal(expected, r.target.Arguments()[0]) {
		return term{}, unsupported(r.node, "tuple get payload mismatch")
	}
	var value term
	var err error
	if ok {
		value, err = e.tupleItem(r, pos)
	} else {
		value, err = e.tupleMiss(r)
	}
	if err != nil {
		return term{}, err
	}
	return e.result(r.target, value.value, all(r.receiver.safe, safe, value.safe)), nil
}

func (e *encoder) dynamicTupleRead(r tupleRead, index term) (term, error) {
	fields := r.receiver.typ.Arguments()
	p, _ := position(strconv.Itoa(len(fields)), index.value)
	out, err := e.tupleMiss(r)
	if err != nil {
		return term{}, err
	}
	for i := range fields {
		if err := e.charge(); err != nil {
			return term{}, err
		}
		item, err := e.tupleItem(r, i)
		if err != nil {
			return term{}, err
		}
		hit := app("=", p, strconv.Itoa(i))
		out.value = app("ite", hit, item.value, out.value)
		out.safe = app("ite", hit, item.safe, out.safe)
	}
	return e.result(r.target, out.value, all(r.receiver.safe, index.safe, out.safe)), nil
}

func (e *encoder) index(n *ast.IndexExpression, t *types.Type, env bindings) (term, error) {
	if e.analysis.TypeApplications[n] {
		return term{}, unsupported(n, "type application is not indexing")
	}
	r, err := e.expression(n.Left, env)
	if err != nil {
		return term{}, err
	}
	return e.readCoordinates(n, r, n.Indices(), t, env)
}

func (e *encoder) readCoordinates(n ast.Node, r term, indices []ast.Expression, t *types.Type, env bindings) (term, error) {
	if len(indices) == 0 {
		return term{}, unsupported(n, "missing subscript coordinate")
	}
	if err := e.charge(); err != nil {
		return term{}, err
	}
	if denseSubscript(r.typ) {
		return e.readDense(n, r, indices, t, env)
	}
	if r.typ.Kind() == types.Never {
		return e.noItem(n, indices, t, env)
	}
	index, err := e.expression(indices[0], env)
	if err != nil {
		return term{}, err
	}
	if index.typ.Kind() == types.Never {
		return e.noItem(n, indices[1:], t, env)
	}
	if len(indices) == 1 {
		return e.positionalRead(n, r, indices[0], index, t, false)
	}
	return e.readNested(n, r, indices, index, t, env)
}

// A Never coordinate either exits or is skipped after a miss. Check the
// remaining annotated syntax, but never use a dummy coordinate as an index.
func (e *encoder) noItem(n ast.Node, remaining []ast.Expression, t *types.Type, env bindings) (term, error) {
	for _, node := range remaining {
		if _, err := e.guardedExpression(node, env, "false"); err != nil {
			return term{}, err
		}
	}
	if t.Kind() == types.Never {
		return term{"true", "false", t}, nil
	}
	return e.absentRead(n, t)
}

func (e *encoder) readDense(n ast.Node, r term, indices []ast.Expression, t *types.Type, env bindings) (term, error) {
	p, err := e.directAddress(r, indices, env)
	if err != nil {
		return term{}, err
	}
	if p.exits {
		return e.noItem(n, nil, t, env)
	}
	return e.lookupValue(n, t, r.typ.Arguments()[0], p.present, p.item(), p.safe, false)
}

func (e *encoder) positionalRead(n ast.Node, r term, syntax ast.Expression, index term, t *types.Type, explicit bool) (term, error) {
	if r.typ.Kind() == types.Tuple {
		return e.tupleLookup(n, r, syntax, index, t, explicit)
	}
	return e.collectionLookup(n, r, []term{index}, t, explicit)
}

func intermediatePayload(n ast.Node, t *types.Type, syntax ast.Expression) (*types.Type, error) {
	switch t.Kind() {
	case types.Array:
		return t.Arguments()[0], nil
	case types.HashMap:
		return t.Arguments()[1], nil
	case types.Tuple:
		return tuplePayload(t, syntax)
	default:
		return nil, unsupported(n, "unsupported intermediate subscript receiver")
	}
}

// Use an explicit Option for the intermediate lookup, so a stored None is
// distinct from a miss. The whole suffix, including its side effects and
// exits, is conditional on the lookup succeeding.
func (e *encoder) readNested(n ast.Node, r term, indices []ast.Expression, index term, t *types.Type, env bindings) (term, error) {
	payload, err := intermediatePayload(n, r.typ, indices[0])
	if err != nil {
		return term{}, err
	}
	opt, err := types.Apply(types.Option, payload)
	if err != nil {
		return term{}, err
	}
	if err = e.register(opt); err != nil {
		return term{}, err
	}
	found, err := e.positionalRead(n, r, indices[0], index, opt, true)
	if err != nil {
		return term{}, err
	}
	e.requireNormal(found.safe)
	absent, err := e.absentRead(n, t)
	if err != nil {
		return term{}, err
	}
	if payload.Kind() == types.Never {
		// Later syntax after a statically absent Tuple slot has no annotations.
		return absent, nil
	}
	return e.readSuffix(n, found, indices[1:], absent, env)
}

func (e *encoder) readSuffix(n ast.Node, found term, indices []ast.Expression, absent term, env bindings) (term, error) {
	l := e.layouts[found.typ.ID()]
	present := l.test(1, found.value)
	item := term{l.field(1, 0, found.value), "true", found.typ.Arguments()[0]}
	local := maps.Clone(env)
	rest, err := e.capture(func() (term, error) { return e.readCoordinates(n, item, indices, absent.typ, local) })
	if err != nil {
		return term{}, err
	}
	run := e.step(e.flow, present, rest)
	e.mergeLoopState(env, local, run)
	inheritDeclarations(env, local, run)
	return e.result(absent.typ, app("ite", present, rest.value.value, absent.value), app("=>", app("not", present), absent.safe)), nil
}
