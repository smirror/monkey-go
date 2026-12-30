package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
	"strconv"
)

func (e *encoder) symbolicTranspose(n *ast.CallExpression, receiver term, t *types.Type) (term, error) {
	axes, err := transposeAxes(n)
	if err != nil {
		return term{}, err
	}
	order, valid := axisOrder(axes)
	if !valid {
		return term{e.placeholder(t), "false", t}, nil
	}
	if err := e.reserveTensor(len(order)); err != nil {
		return term{}, err
	}
	m := e.sequenceLayout(receiver)
	safe := all(receiver.safe, app("=", m.rank, strconv.Itoa(len(order))))
	shape, strides := e.permutedAxes(m.shape, order)
	data, err := e.transposeData(m, strides, safe)
	if err != nil {
		return term{}, err
	}
	return e.result(t, e.packSequence(t, shape, data), safe), nil
}

func axisOrder(axes []int64) ([]int, bool) {
	order := make([]int, len(axes))
	seen := make([]bool, len(axes))
	for i, axis := range axes {
		j, ok := sequence.Position(len(axes), axis)
		if !ok || seen[j] {
			return nil, false
		}
		seen[j], order[i] = true, j
	}
	return order, true
}

type transposeAxis struct {
	dim, sourceStride, targetStride string
}

// Row-major strides are products of trailing dimensions. The permutation
// changes the target stride but not the source stride for each axis.
func (e *encoder) permutedAxes(shape string, order []int) (string, []transposeAxis) {
	src := make([]transposeAxis, len(order))
	stride := "1"
	for i := len(order) - 1; i >= 0; i-- {
		dim := e.define("Int", app("seq.nth", shape, strconv.Itoa(i)))
		src[i] = transposeAxis{dim: dim, sourceStride: stride}
		stride = e.define("Int", app("*", stride, dim))
	}
	units := make([]string, len(order))
	stride = "1"
	for i := len(order) - 1; i >= 0; i-- {
		axis := &src[order[i]]
		axis.targetStride = stride
		units[i] = app("seq.unit", axis.dim)
		stride = e.define("Int", app("*", stride, axis.dim))
	}
	return sequenceUnits("(Seq Int)", units), src
}

// Define a fresh sequence, not a constraint on the inputs. There is one
// source read per output position. Zero volume and unsafe paths require no
// reads, so no coordinate calculation depends on division by zero.
func (e *encoder) transposeData(m sequenceMetadata, axes []transposeAxis, safe string) (string, error) {
	out := e.placeholder(m.dataType)
	length := app("ite", safe, app("seq.len", m.data), "0")
	items, err := e.quantifiedIndex(out, func(i string) (string, error) {
		offset := transposeOffset(i, axes)
		return app("=", app("seq.nth", out, i), app("seq.nth", m.data, offset)), nil
	})
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&e.out, "(assert %s)\n", all(app("=", app("seq.len", out), length), items))
	return out, nil
}

func transposeOffset(i string, axes []transposeAxis) string {
	if len(axes) == 0 {
		return "0"
	}
	parts := []string{"0"}
	for _, axis := range axes {
		coord := app("mod", app("div", i, axis.targetStride), axis.dim)
		parts = append(parts, app("*", coord, axis.sourceStride))
	}
	return app("+", parts...)
}
