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
	return e.readCoordinates(indexPath{n, n.Indices(), t, env}, r)
}

type indexPath struct {
	node    ast.Node
	indices []ast.Expression
	result  *types.Type
	env     bindings
}

func (e *encoder) readCoordinates(path indexPath, r term) (term, error) {
	if len(path.indices) == 0 {
		return term{}, unsupported(path.node, "missing subscript coordinate")
	}
	if err := e.charge(); err != nil {
		return term{}, err
	}
	site := lookupSite{path.node, path.result, false}
	if r.typ.Kind() == types.Tensor || r.typ.Kind() == types.Matrix {
		coords, err := e.tensorCoordinates(path.indices, path.env)
		if err != nil {
			return term{}, err
		}
		return e.collectionLookup(site, r, coords)
	}
	index, err := e.expression(path.indices[0], path.env)
	if err != nil {
		return term{}, err
	}
	if len(path.indices) == 1 {
		return e.readSlot(site, r, path.indices[0], index)
	}
	return e.intermediateSlot(path, r, index)
}

func (e *encoder) readSlot(site lookupSite, r term, syntax ast.Expression, index term) (term, error) {
	if r.typ.Kind() == types.Tuple {
		return e.tupleLookup(site, r, syntax, index)
	}
	return e.collectionLookup(site, r, []term{index})
}

func (path indexPath) payload(t *types.Type) (*types.Type, error) {
	switch t.Kind() {
	case types.String:
		return types.Text, nil
	case types.Array:
		return t.Arguments()[0], nil
	case types.HashMap:
		return t.Arguments()[1], nil
	case types.Tuple:
		return tuplePayload(t, path.indices[0])
	default:
		return nil, unsupported(path.node, "unsupported intermediate subscript receiver")
	}
}

// Keep the outer Option distinct from a stored None. Guard later
// coordinates, including their safety obligations, by every earlier hit.
func (e *encoder) intermediateSlot(path indexPath, r, index term) (term, error) {
	payload, err := path.payload(r.typ)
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
	found, err := e.readSlot(lookupSite{path.node, opt, true}, r, path.indices[0], index)
	if err != nil {
		return term{}, err
	}
	absent, err := e.absentRead(path.node, path.result)
	if err != nil {
		return term{}, err
	}
	if payload.Kind() == types.Never {
		// No later coordinates are annotated after a statically absent tuple slot.
		return e.result(path.result, absent.value, all(found.safe, absent.safe)), nil
	}
	l := e.layouts[opt.ID()]
	path.indices = path.indices[1:]
	rest, err := e.readCoordinates(path, term{l.field(1, 0, found.value), "true", payload})
	if err != nil {
		return term{}, err
	}
	return e.guardedLookup(found.safe, l.test(1, found.value), rest, absent), nil
}

func (e *encoder) guardedLookup(safe, present string, hit, miss term) term {
	value := app("ite", present, hit.value, miss.value)
	return e.result(hit.typ, value, all(safe, app("ite", present, hit.safe, miss.safe)))
}
