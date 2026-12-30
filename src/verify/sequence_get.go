package verify

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strconv"
)

func (e *encoder) sequenceGetMethod(n ast.Node, receiver term, args []term, t *types.Type) (term, error) {
	if len(args) != 1 || args[0].typ.Kind() != types.Array {
		return e.collectionLookup(lookupSite{n, t, true}, receiver, args)
	}
	vector := args[0]
	if !types.Equal(vector.typ.Arguments()[0], types.I64) {
		return term{}, unsupported(n, "coordinate array must contain i64")
	}
	if receiver.typ.Kind() == types.Tensor {
		return e.tensorVectorGet(n, receiver, vector, t)
	}
	rank, known := receiver.typ.SequenceRank()
	if !known {
		return term{}, unsupported(n, "unknown sequence rank")
	}
	coords := make([]term, rank)
	for i := range coords {
		coords[i] = term{app("seq.nth", vector.value, strconv.Itoa(i)), "true", types.I64}
	}
	found, err := e.collectionLookup(lookupSite{n, t, true}, receiver, coords)
	if err != nil {
		return term{}, err
	}
	lengthOK := app("=", app("seq.len", vector.value), strconv.Itoa(rank))
	absent := e.layouts[t.ID()].ctor(0)
	return e.result(t, app("ite", lengthOK, found.value, absent), all(receiver.safe, vector.safe, app("=>", lengthOK, found.safe))), nil
}
