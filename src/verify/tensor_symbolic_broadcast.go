package verify

import (
	"monkey-go/src/object"
	"monkey-go/src/sequence"
	"monkey-go/src/types"
	"strconv"
)

// A literal target bounds the expansion even for an unknown source rank.
func (e *encoder) symbolicBroadcast(receiver term, t *types.Type, shape []int) (term, error) {
	count, valid := object.DenseElementCount(shape)
	if !valid || count > sequence.MaxDenseElements {
		return e.tensorError(t, receiver.safe, sequence.InvalidBroadcast)
	}
	if err := e.reserveTensor(count * (1 + len(shape))); err != nil {
		return term{}, err
	}
	miss, err := e.tensorError(t, receiver.safe, sequence.InvalidBroadcast)
	if err != nil {
		return term{}, err
	}
	m := e.sequenceLayout(receiver)
	dims, compatible := e.broadcastDimensions(m, shape)
	values := make([]term, count)
	for i := range values {
		offset := e.broadcastOffset(i, shape, dims)
		values[i] = term{app("seq.nth", m.data, offset), "true", receiver.typ.Arguments()[0]}
	}
	match := e.tensorOutput(t, shape, values, receiver.safe)
	return e.shapeChoice(compatible, match, miss), nil
}

// Align trailing axes by padding the source on the left with ones. Check
// even zero-volume targets: e.g. [2,0] cannot broadcast to [3,0].
func (e *encoder) broadcastDimensions(m sequenceMetadata, shape []int) ([]string, string) {
	shift := e.define("Int", app("-", strconv.Itoa(len(shape)), m.rank))
	checks := []string{app(">=", shift, "0")}
	dims := make([]string, len(shape))
	for i, size := range shape {
		j := app("-", strconv.Itoa(i), shift)
		dim := e.define("Int", app("ite", app("<", j, "0"), "1", app("seq.nth", m.shape, j)))
		dims[i] = dim
		checks = append(checks, any(app("=", dim, "1"), app("=", dim, strconv.Itoa(size))))
	}
	return dims, all(checks...)
}

// Only called for positive-volume targets. Singleton source axes always
// read coordinate zero, including the synthetic leading dimensions.
func (e *encoder) broadcastOffset(flat int, shape []int, dims []string) string {
	offset, stride := "0", "1"
	for i := len(shape) - 1; i >= 0; i-- {
		coord := app("ite", app("=", dims[i], "1"), "0", strconv.Itoa(flat%shape[i]))
		offset = e.define("Int", app("+", offset, app("*", coord, stride)))
		stride = e.define("Int", app("*", stride, dims[i]))
		flat /= shape[i]
	}
	return offset
}
