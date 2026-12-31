package verify

import (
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
		if x.Operator == "-" {
			if v, ok := x.Right.(*ast.IntegerLiteral); ok {
				return -v.Value, true
			}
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
func (e *encoder) tupleLookup(site lookupSite, r term, syntax ast.Expression, index term) (term, error) {
	if !types.Equal(index.typ, types.I64) {
		return term{}, unsupported(site.node, "tuple coordinate must be i64")
	}
	var selected term
	var err error
	if i, known := tupleLiteralPosition(syntax); known {
		selected, err = e.literalTupleSlot(site, r, i)
	} else {
		selected, err = e.dynamicTupleSlot(site, r, index.value)
	}
	if err != nil {
		return term{}, err
	}
	return e.result(site.result, selected.value, all(r.safe, index.safe, selected.safe)), nil
}

func (e *encoder) tupleField(r term, i int, field *types.Type) term {
	return term{e.layouts[r.typ.ID()].field(0, i, r.value), "true", field}
}

func (e *encoder) literalTupleSlot(site lookupSite, r term, i int64) (term, error) {
	fields := r.typ.Arguments()
	pos, ok := sequence.Position(len(fields), i)
	if !ok {
		if site.explicit && !isAbsentTupleOption(site.result) {
			return term{}, unsupported(site.node, "absent tuple get result")
		}
		return e.tupleMiss(site)
	}
	v := e.tupleField(r, pos, fields[pos])
	if site.explicit {
		return e.lookupValue(site.node, site.result, v.typ, "true", v.value, v.safe, true)
	}
	return e.widen(site.node, v, site.result)
}

func isAbsentTupleOption(t *types.Type) bool {
	return t.Kind() == types.Option && t.Arguments()[0].Kind() == types.Never
}

func (e *encoder) tupleMiss(site lookupSite) (term, error) {
	if !site.explicit {
		return e.absentRead(site.node, site.result)
	}
	if site.result.Kind() != types.Option {
		return term{}, unsupported(site.node, "tuple get result")
	}
	return term{e.layouts[site.result.ID()].ctor(0), "true", site.result}, nil
}

func (e *encoder) dynamicTupleSlot(site lookupSite, r term, index string) (term, error) {
	selected, err := e.tupleMiss(site)
	if err != nil {
		return term{}, err
	}
	fields := r.typ.Arguments()
	p, _ := position(strconv.Itoa(len(fields)), index)
	for i, field := range fields {
		if err := e.charge(); err != nil {
			return term{}, err
		}
		part, err := e.tupleHit(site, e.tupleField(r, i, field))
		if err != nil {
			return term{}, err
		}
		selected = e.guardedLookup("true", app("=", p, strconv.Itoa(i)), part, selected)
	}
	return selected, nil
}

func (e *encoder) tupleHit(site lookupSite, item term) (term, error) {
	if !site.explicit {
		return e.widen(site.node, item, site.result)
	}
	payload, err := e.widen(site.node, item, site.result.Arguments()[0])
	if err != nil {
		return term{}, err
	}
	value := e.layouts[site.result.ID()].construct(1, []string{payload.value})
	return term{value, payload.safe, site.result}, nil
}

func (e *encoder) index(n *ast.IndexExpression, t *types.Type, env bindings) (term, error) {
	if e.analysis.TypeApplications[n] {
		return term{}, unsupported(n, "type application is not indexing")
	}
	r, err := e.expression(n.Left, env)
	if err != nil {
		return term{}, err
	}
	read := indexRead{node: n, indices: n.Indices(), result: t}
	return e.readCoordinates(read, r, env)
}

// A nested read consumes coordinates but keeps the original diagnostic site.
type indexRead struct {
	node    *ast.IndexExpression
	indices []ast.Expression
	result  *types.Type
}

func (e *encoder) readCoordinates(read indexRead, r term, env bindings) (term, error) {
	if len(read.indices) == 0 {
		return term{}, unsupported(read.node, "missing subscript coordinate")
	}
	if err := e.charge(); err != nil {
		return term{}, err
	}
	if denseSubscript(r.typ) {
		return e.readDense(read, r, env)
	}
	if r.typ.Kind() == types.Never {
		return e.noItem(read, env)
	}
	index, err := e.expression(read.indices[0], env)
	if err != nil {
		return term{}, err
	}
	if index.typ.Kind() == types.Never {
		read.indices = read.indices[1:]
		return e.noItem(read, env)
	}
	if len(read.indices) == 1 {
		site := lookupSite{node: read.node, result: read.result}
		return e.positionalRead(site, r, read.indices[0], index)
	}
	return e.readNested(read, r, index, env)
}

// A Never coordinate either exits or is skipped after a miss. Check the
// remaining annotated syntax, but never use a dummy coordinate as an index.
func (e *encoder) noItem(read indexRead, env bindings) (term, error) {
	for _, node := range read.indices {
		if _, err := e.guardedExpression(node, env, "false"); err != nil {
			return term{}, err
		}
	}
	if read.result.Kind() == types.Never {
		return term{"true", "false", read.result}, nil
	}
	return e.absentRead(read.node, read.result)
}

func (e *encoder) readDense(read indexRead, r term, env bindings) (term, error) {
	p, err := e.directAddress(r, read.indices, env)
	if err != nil {
		return term{}, err
	}
	if p.exits {
		read.indices = nil // directAddress already checked every coordinate.
		return e.noItem(read, env)
	}
	return e.lookupValue(read.node, read.result, r.typ.Arguments()[0], p.present, p.item(), p.safe, false)
}

func (e *encoder) positionalRead(site lookupSite, r term, syntax ast.Expression, index term) (term, error) {
	if r.typ.Kind() == types.Tuple {
		return e.tupleLookup(site, r, syntax, index)
	}
	return e.collectionLookup(site, r, []term{index})
}

func intermediatePayload(n ast.Node, t *types.Type, syntax ast.Expression) (*types.Type, error) {
	switch t.Kind() {
	case types.String:
		return types.Text, nil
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
func (e *encoder) readNested(read indexRead, r term, index term, env bindings) (term, error) {
	payload, err := intermediatePayload(read.node, r.typ, read.indices[0])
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
	site := lookupSite{node: read.node, result: opt, explicit: true}
	found, err := e.positionalRead(site, r, read.indices[0], index)
	if err != nil {
		return term{}, err
	}
	e.requireNormal(found.safe)
	absent, err := e.absentRead(read.node, read.result)
	if err != nil {
		return term{}, err
	}
	if payload.Kind() == types.Never {
		// Later syntax after a statically absent Tuple slot has no annotations.
		return absent, nil
	}
	suffix := indexRead{node: read.node, indices: read.indices[1:], result: absent.typ}
	return e.readSuffix(suffix, found, absent, env)
}

func (e *encoder) readSuffix(suffix indexRead, found, absent term, env bindings) (term, error) {
	l := e.layouts[found.typ.ID()]
	present := l.test(1, found.value)
	item := term{l.field(1, 0, found.value), "true", found.typ.Arguments()[0]}
	scope := env.branch()
	rest, err := e.capture(func() (term, error) { return e.readCoordinates(suffix, item, scope.local) })
	if err != nil {
		return term{}, err
	}
	run := e.joinBranch(scope, present, rest)
	inheritDeclarations(env, scope.local, run)
	return e.result(absent.typ, app("ite", present, rest.value.value, absent.value), app("=>", app("not", present), absent.safe)), nil
}

func (e *encoder) guardedLookup(safe, present string, hit, miss term) term {
	value := app("ite", present, hit.value, miss.value)
	return e.result(hit.typ, value, all(safe, app("ite", present, hit.safe, miss.safe)))
}
