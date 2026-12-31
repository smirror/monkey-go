package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strconv"
)

// A negative volume encodes an invalid dimension. Compute in mathematical
// integers so any zero axis wins over an otherwise overflowing product.
func (e *encoder) declareTensorFunctions() {
	if e.tensorFunctions {
		return
	}
	e.tensorFunctions = true
	e.out.WriteString(`(define-fun-rec volume ((s (Seq Int)) (n Int)) Int
 (ite (<= n 0) 1
  (let ((d (seq.nth s (- n 1))) (v (volume s (- n 1))))
   (ite (or (< d 0) (> d 9223372036854775807) (< v 0)) (- 1) (* d v)))))
(define-fun-rec coordinate ((s (Seq Int)) (c (Seq Int)) (n Int)) Int
 (ite (<= n 0) 0
  (let ((d (seq.nth s (- n 1))) (x (seq.nth c (- n 1))) (p (coordinate s c (- n 1))))
   (let ((i (ite (< x 0) (+ d x) x)))
    (ite (or (< p 0) (< i 0) (>= i d)) (- 1) (+ (* p d) i))))))
`)
}

func (e *encoder) registerDense(t *types.Type) error {
	values, err := types.Apply(types.Array, t.Arguments()[0])
	if err != nil {
		return err
	}
	if t.Kind() == types.Matrix {
		return e.registerFields(t, [][]*types.Type{{types.I64, types.I64, values}})
	}
	dims, _ := types.Apply(types.Array, types.I64)
	return e.registerFields(t, [][]*types.Type{{dims, values}})
}

func (e *encoder) validDense(t *types.Type, value string) (string, error) {
	if t.Kind() == types.Matrix {
		return e.validMatrix(t, value)
	}
	e.declareTensorFunctions()
	m := e.sequenceLayout(term{value, "true", t})
	valid, err := e.validTensorData(m)
	if err != nil {
		return "", err
	}
	rank, rankOK := m.rank, inRange(m.rank, types.I64)
	if r, known := t.SequenceRank(); known {
		rank = strconv.Itoa(r)
		rankOK = app("=", m.rank, rank)
	}
	return all(rankOK, app("=", app("volume", m.shape, rank), e.dataLength(m.dataType, m.data)), valid), nil
}

func (e *encoder) widenTensor(n ast.Node, v term, t *types.Type) (term, error) {
	if v.typ.Kind() == types.Union {
		return e.convertUnion(n, v, t, false)
	}
	if t.Kind() == v.typ.Kind() {
		switch t.Kind() {
		case types.Option:
			return e.convertOption(n, v, t, false)
		case types.Result:
			return e.convertResult(n, v, t, false)
		}
	}
	if !canWidenRank(v.typ, t) {
		return term{}, unsupported(n, "unsupported type widening")
	}
	m := e.sequenceLayout(v)
	out := e.result(t, e.packSequence(t, m.shape, m.data), v.safe)
	return e.sameShape(out, v), nil
}

func canWidenRank(source, target *types.Type) bool {
	if target.Kind() != types.Tensor {
		return false
	}
	if _, fixed := target.SequenceRank(); fixed {
		return false
	}
	if _, known := source.SequenceRank(); !known {
		return false
	}
	return types.Equal(source.Arguments()[0], target.Arguments()[0])
}

// Construct the canonical representation after a rank-changing operation.
// Shape compatibility and payload length are obligations of the caller.
func (e *encoder) packSequence(t *types.Type, shape, data string) string {
	switch t.Kind() {
	case types.Array:
		return data
	case types.Matrix:
		return e.layouts[t.ID()].construct(0, []string{app("seq.nth", shape, "0"), app("seq.nth", shape, "1"), data})
	default:
		return e.layouts[t.ID()].construct(0, []string{shape, data})
	}
}

// A finite prefix recurrence avoids mixing an unrelated universal
// quantifier with the symbolic rank recurrence when constructing models.
func (e *encoder) validTensorData(m sequenceMetadata) (string, error) {
	if e.layouts[m.dataType.ID()].recursive {
		// The group's array predicate already checks every element.
		return e.valid(m.dataType, m.data)
	}
	length := app("seq.len", m.data)
	valid, err := e.valid(m.dataType.Arguments()[0], app("seq.nth", "xs", app("-", "n", "1")))
	if err != nil {
		return "", err
	}
	if valid == "true" {
		return inRange(length, types.I64), nil
	}
	e.next++
	name := "tensorData" + strconv.Itoa(e.next)
	fmt.Fprintf(&e.out, "(define-fun-rec %s ((xs %s) (n Int)) Bool (ite (<= n 0) true (and %s (%s xs (- n 1)))))\n", name, e.sort(m.dataType), valid, name)
	return all(inRange(length, types.I64), app(name, m.data, length)), nil
}
