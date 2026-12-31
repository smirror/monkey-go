package object

import (
	"errors"
	"reflect"
)

// EqualValues is shared by interpreter and future VM. Composite values
// compare structurally; function/builtin/range values retain identity.
// No user code runs during comparison. Host-created cyclic composites
// terminate by remembering pairs of visited objects.
func EqualValues(left, right Object) (bool, error) {
	var comparison valueComparison
	return comparison.equal(left, right)
}

type objectPair struct{ left, right Object }

type valueComparison struct {
	seen map[objectPair]bool
}

func (c *valueComparison) equal(left, right Object) (bool, error) {
	if left == nil || right == nil {
		return false, errors.New("invalid host value in equality")
	}
	if l, ok := left.(DefinedValue); ok {
		r, ok := right.(DefinedValue)
		if !ok || !sameDefinedType(l, r) {
			return false, nil
		}
		return c.equal(l.BaseValue(), r.BaseValue())
	}
	if _, ok := right.(DefinedValue); ok {
		return false, nil
	}
	if numeric(left) && numeric(right) {
		return numericEquality(left, right)
	}
	if reflect.TypeOf(left) != reflect.TypeOf(right) {
		return false, nil
	}
	return c.sameType(left, right)
}

func numeric(value Object) bool {
	return NumberDescriptor(value) != nil
}

func numericEquality(left, right Object) (bool, error) {
	if nonfinite(left) || nonfinite(right) {
		return false, errors.New("non-finite float value")
	}
	return CompareNumbers(left, right) == 0, nil
}

func nonfinite(value Object) bool {
	return !FiniteNumber(value)
}

func (c *valueComparison) sameType(left, right Object) (bool, error) {
	switch l := left.(type) {
	case *Function:
		return genericOrigin(l) == genericOrigin(right.(*Function)), nil
	case interface{ CallableIdentity() Object }:
		return identityEquality(l.CallableIdentity(), right.(interface{ CallableIdentity() Object }).CallableIdentity())
	case *DynamicValue:
		return c.dynamicEquality(l, right.(*DynamicValue))
	case *Boolean:
		return l.Value == right.(*Boolean).Value, nil
	case *String:
		return l.Value == right.(*String).Value, nil
	case *Unit:
		return true, nil
	case *Array, *HashMap, *Option, *Result, *Tuple, *Record, *Matrix, *Tensor, *Enum:
		return c.composite(left, right)
	default:
		return identityEquality(left, right)
	}
}

func (c *valueComparison) dynamicEquality(l, r *DynamicValue) (bool, error) {
	if l.contract.ID() != r.contract.ID() || l.layout.ID() != r.layout.ID() {
		return false, nil
	}
	return c.equal(l.value, r.value)
}

func identityEquality(left, right Object) (bool, error) {
	if !reflect.ValueOf(left).Comparable() {
		return false, errors.New("unsupported host value in equality")
	}
	return left == right, nil
}

func (c *valueComparison) composite(left, right Object) (bool, error) {
	if c.visited(left, right) {
		return true, nil
	}
	switch l := left.(type) {
	case *Array:
		return c.arrays(l, right.(*Array))
	case *Tuple:
		return c.sequences(l.Elements, right.(*Tuple).Elements)
	case *Record:
		return c.records(l, right.(*Record))
	case *Enum:
		return c.enums(l, right.(*Enum))
	case *Matrix:
		return c.matrices(l, right.(*Matrix))
	case *Tensor:
		return c.dense(l.storage, right.(*Tensor).storage)
	case *HashMap:
		return c.hashes(l, right.(*HashMap))
	case *Option:
		return c.options(l, right.(*Option))
	default:
		return c.results(left.(*Result), right.(*Result))
	}
}

func (c *valueComparison) visited(left, right Object) bool {
	pair := objectPair{left, right}
	if c.seen[pair] {
		return true
	}
	if c.seen == nil {
		c.seen = make(map[objectPair]bool)
	}
	c.seen[pair] = true
	return false
}

func (c *valueComparison) arrays(left, right *Array) (bool, error) {
	if left.Len() != right.Len() {
		return false, nil
	}
	for i := 0; i < left.Len(); i++ {
		a, _ := left.At(int64(i))
		b, _ := right.At(int64(i))
		if equal, err := c.equal(a, b); !equal || err != nil {
			return equal, err
		}
	}
	return true, nil
}

func sameDefinedType(a, b DefinedValue) bool { return a.DefinedType().ID() == b.DefinedType().ID() }

func genericOrigin(f *Function) *Function {
	if f.GenericOrigin != nil {
		return f.GenericOrigin
	}
	return f
}
