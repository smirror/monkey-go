package verify

import (
	"fmt"
	"monkey-go/src/types"
	"strconv"
)

func (e *encoder) reserveTensor(size int) error {
	if size > e.budget {
		return fmt.Errorf("tensor verification expansion limit exceeded")
	}
	e.budget -= size
	return nil
}

func (e *encoder) tensorError(t *types.Type, safe, message string) (term, error) {
	reason, err := e.message(message)
	if err != nil {
		return term{}, err
	}
	return e.result(t, e.layouts[t.ID()].construct(1, []string{reason}), safe), nil
}

func shapeUnits(shape []int) string {
	units := make([]string, len(shape))
	for i, n := range shape {
		units[i] = app("seq.unit", strconv.Itoa(n))
	}
	return sequenceUnits("(Seq Int)", units)
}

func (e *encoder) tensorOutput(t *types.Type, shape []int, values []term, safe string) term {
	target := t
	if t.Kind() == types.Result {
		target = t.Arguments()[0]
	}
	array, _ := types.Apply(types.Array, target.Arguments()[0])
	units := make([]string, len(values))
	safety := []string{safe}
	for i, v := range values {
		units[i] = app("seq.unit", v.value)
		if v.safe != "true" {
			safety = append(safety, v.safe)
		}
	}
	data := sequenceUnits(e.sort(array), units)
	out := e.packSequence(target, shapeUnits(shape), data)
	if t.Kind() == types.Result {
		out = e.layouts[t.ID()].construct(0, []string{out})
	}
	return e.shaped(e.result(t, out, all(safety...)), shape)
}
