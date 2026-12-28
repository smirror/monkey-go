package types

import (
	"fmt"
	"strconv"
)

// MaxSourceTensorRank bounds source rank metadata independently of element count.
// Dynamic-rank values retain the existing runtime shape limits.
const MaxSourceTensorRank = 64

// FixedTensor builds an internal static rank descriptor. Rank is a value
// parameter of Tensor, not a general type argument or a type variable.
// Rank 1 and 2 retain the existing canonical Array and Matrix kinds.
func FixedTensor(element *Type, rank int) (*Type, error) {
	if rank < 0 || element.Kind() == Invalid || element.IsNatural() {
		return nil, fmt.Errorf("invalid fixed Tensor rank or element")
	}
	switch rank {
	case 1:
		return Apply(Array, element)
	case 2:
		return Apply(Matrix, element)
	default:
		return &Type{
			kind: Tensor, args: []*Type{element},
			fixedTensorRank: true, tensorRank: rank,
			id: ID(fixedTensorIdentity(element.String(), rank)),
		}, nil
	}
}

// SequenceRank returns the static rank of a sequence, when known.
// Dynamic Tensor and non-sequence types return false.
func (t *Type) SequenceRank() (int, bool) {
	switch t.Kind() {
	case Array:
		return 1, true
	case Matrix:
		return 2, true
	case Tensor:
		return t.tensorRank, t.fixedTensorRank
	default:
		return 0, false
	}
}

func fixedTensorIdentity(element string, rank int) string {
	return "Tensor<" + element + "," + strconv.Itoa(rank) + ">"
}

func canonicalTensor(t *Type, names map[ID]string, depth int) string {
	element := canonicalType(t.args[0], names, depth)
	if t.fixedTensorRank {
		return fixedTensorIdentity(element, t.tensorRank)
	}
	return "Tensor<" + element + ">"
}

func sameTensorRank(a, b *Type) bool {
	return a.fixedTensorRank == b.fixedTensorRank && a.tensorRank == b.tensorRank
}

// Rebuilding a checked structural constructor must retain non-type
// parameters as well as its substituted type arguments.
func (t *Type) reapplyStructural(args []*Type) *Type {
	if t.fixedTensorRank {
		result, _ := FixedTensor(args[0], t.tensorRank)
		return result
	}
	result, _ := Apply(t.Kind(), args...)
	return result
}
