package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strconv"
)

type tensorAddress struct {
	data, offset, present, safe string
}

func (p tensorAddress) item() string { return app("seq.nth", p.data, p.offset) }

func (e *encoder) tensorCoordinates(indices []ast.Expression, env bindings) ([]term, error) {
	values := make([]term, len(indices))
	for i, index := range indices {
		v, err := e.expression(index, env)
		if err != nil {
			return nil, err
		}
		if !types.Equal(v.typ, types.I64) {
			return nil, unsupported(index, "tensor coordinates must be i64")
		}
		values[i] = v
	}
	return values, nil
}

// Direct subscripts evaluate coordinates only while the previous prefix
// is in bounds. Explicit get evaluates all arguments, even on a rank miss.
func (e *encoder) tensorAddress(r term, coords []term, eager bool) tensorAddress {
	m := e.sequenceLayout(r)
	p := tensorAddress{m.data, "0", app("=", m.rank, strconv.Itoa(len(coords))), r.safe}
	for i, c := range coords {
		dim := app("seq.nth", m.shape, strconv.Itoa(i))
		index, inside := position(dim, c.value)
		safe := c.safe
		if !eager {
			safe = app("=>", p.present, c.safe)
		}
		p.safe = e.define("Bool", all(p.safe, safe))
		p.offset = e.define("Int", app("+", app("*", p.offset, dim), index))
		p.present = e.define("Bool", all(p.present, inside))
	}
	return p
}

func (e *encoder) tensorVectorGet(n ast.Node, r, vector term, t *types.Type) (term, error) {
	e.declareTensorFunctions()
	m := e.sequenceLayout(r)
	arity := app("=", m.rank, app("seq.len", vector.value))
	offset := e.define("Int", app("ite", arity, app("coordinate", m.shape, vector.value, m.rank), "(- 1)"))
	return e.lookupValue(n, t, r.typ.Arguments()[0], app(">=", offset, "0"), app("seq.nth", m.data, offset), all(r.safe, vector.safe), true)
}

// A dynamic rank mismatch can suppress even the first coordinate.
func (e *encoder) guardedSubscript(x *ast.IndexExpression) bool {
	if e.analysis.TypeApplications[x] {
		return false
	}
	return len(x.Indices()) != 1 || e.nodeType(x.Left).Kind() == types.Tensor
}
