package object

import (
	"errors"
	"math"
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
	if numeric(left) && numeric(right) {
		return numericEquality(left, right)
	}
	if reflect.TypeOf(left) != reflect.TypeOf(right) {
		return false, nil
	}
	return c.sameType(left, right)
}

func numeric(value Object) bool {
	switch value.(type) {
	case *Integer, *Float:
		return true
	default:
		return false
	}
}

func numericEquality(left, right Object) (bool, error) {
	if nonfinite(left) || nonfinite(right) {
		return false, errors.New("non-finite float value")
	}
	return CompareNumbers(left, right) == 0, nil
}

func nonfinite(value Object) bool {
	if f, ok := value.(*Float); ok {
		return math.IsNaN(f.Value) || math.IsInf(f.Value, 0)
	}
	return false
}

func (c *valueComparison) sameType(left, right Object) (bool, error) {
	switch l := left.(type) {
	case *Boolean:
		return l.Value == right.(*Boolean).Value, nil
	case *String:
		return l.Value == right.(*String).Value, nil
	case *Unit:
		return true, nil
	case *Array, *HashMap, *Option, *Result, *Tuple, *Record, *Matrix, *Enum:
		return c.composite(left, right)
	default:
		return identityEquality(left, right)
	}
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
		return c.sequences(l.Elements, right.(*Array).Elements)
	case *Tuple:
		return c.sequences(l.Elements, right.(*Tuple).Elements)
	case *Record:
		return c.records(l, right.(*Record))
	case *Enum:
		return c.enums(l, right.(*Enum))
	case *Matrix:
		return c.matrices(l, right.(*Matrix))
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
