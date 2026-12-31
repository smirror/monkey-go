package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strconv"
)

type tensorAddress struct {
	data, shape, offset, present, safe string
	exits                              bool // a Never coordinate leaves no path that can reach an item
}

func denseSubscript(t *types.Type) bool { return t.Kind() == types.Tensor || t.Kind() == types.Matrix }
func (p tensorAddress) item() string    { return app("seq.nth", p.data, p.offset) }

func (e *encoder) startAddress(r term, count int) tensorAddress {
	m := e.sequenceLayout(r)
	return tensorAddress{data: m.data, shape: m.shape, offset: "0", present: app("=", m.rank, strconv.Itoa(count)), safe: r.safe}
}

func (e *encoder) advanceAddress(p *tensorAddress, i int, c term) {
	dim := app("seq.nth", p.shape, strconv.Itoa(i))
	index, inside := position(dim, c.value)
	p.offset = e.define("Int", app("+", app("*", p.offset, dim), index))
	p.present = e.define("Bool", all(p.present, inside))
	p.safe = e.define("Bool", all(p.safe, c.safe))
}

// Rank mismatch can suppress even the first coordinate. Each subsequent
// coordinate runs only while the whole previous prefix is in bounds.
func (e *encoder) directAddress(r term, indices []ast.Expression, env bindings) (tensorAddress, error) {
	if r.typ.Kind() == types.Matrix && len(indices) != 2 {
		return tensorAddress{}, unsupported(indices[0], "matrix coordinate count")
	}
	p := e.startAddress(r, len(indices))
	for i, node := range indices {
		c, err := e.guardedExpression(node, env, p.present)
		if err != nil {
			return tensorAddress{}, err
		}
		if c.typ.Kind() == types.Never {
			p.exits = true
			p.present = "false"
			continue
		}
		if !types.Equal(c.typ, types.I64) {
			return tensorAddress{}, unsupported(node, "tensor coordinates must be i64")
		}
		e.advanceAddress(&p, i, c)
	}
	return p, nil
}

// Explicit .get arguments are eager, even on a rank or prefix miss.
func (e *encoder) eagerAddress(r term, coords []term) tensorAddress {
	p := e.startAddress(r, len(coords))
	for i, c := range coords {
		e.advanceAddress(&p, i, c)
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
