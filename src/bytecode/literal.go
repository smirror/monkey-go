package bytecode

import (
	"fmt"
	"math"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

// Literal stores only supported immutable scalar values, not arbitrary Go
// objects. The instruction stream and pool are currently an in-memory API.
type Literal struct {
	Kind types.Kind
	Integer int64
	Float float64
	Bool bool
	Text string
}

func (l Literal) Value() (object.Object, error) {
	switch l.Kind {
	case types.Integer:
		return &object.Integer{Value: l.Integer}, nil
	case types.Float:
		if math.IsNaN(l.Float) || math.IsInf(l.Float, 0) {
			return nil, fmt.Errorf("non-finite float constant")
		}
		return &object.Float{Value: l.Float}, nil
	case types.Boolean:
		return &object.Boolean{Value: l.Bool}, nil
	case types.String:
		return &object.String{Value: l.Text}, nil
	case types.Unit:
		return &object.Unit{}, nil
	default:
		return nil, fmt.Errorf("unsupported constant kind %d", l.Kind)
	}
}

