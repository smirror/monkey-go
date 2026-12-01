package object

import (
	"math"
	"testing"
)

func requireEqualValues(t *testing.T, left, right Object, want bool) {
	t.Helper()
	got, err := EqualValues(left, right)
	if err != nil || got != want {
		t.Fatalf("equality = %t, %v; want %t", got, err, want)
	}
}

func arrayOf(values ...Object) *Array { return &Array{Elements: values} }

func TestStructuralValues(t *testing.T) {
	for _, tc := range []struct {
		left, right Object
		want        bool
	}{
		{arrayOf(&Integer{Value: 1}), arrayOf(&Float{Value: 1}), true},
		{arrayOf(&Integer{Value: 9007199254740993}), arrayOf(&Float{Value: 9007199254740992}), false},
		{arrayOf(), arrayOf(&Unit{}), false},
		{arrayOf(&Integer{Value: 1}), arrayOf(&Integer{Value: 2}), false},
		{&Option{}, &Option{}, true},
		{&Result{}, &Result{}, true},
		{&Boolean{Value: true}, &Boolean{Value: true}, true},
		{&Unit{}, &Unit{}, true},
		{&String{Value: "a"}, &String{Value: "b"}, false},
		{&Integer{}, &Boolean{}, false},
	} {
		requireEqualValues(t, tc.left, tc.right, tc.want)
	}
}

func TestCyclicArrays(t *testing.T) {
	left, right := arrayOf(), arrayOf()
	left.Elements = []Object{left, &Integer{Value: 1}}
	right.Elements = []Object{right, &Integer{Value: 1}}
	requireEqualValues(t, left, right, true)
	right.Elements[1] = &Integer{Value: 2}
	requireEqualValues(t, left, right, false)
}

func TestCyclicHashMaps(t *testing.T) {
	key := &String{Value: "self"}
	left, right := &HashMap{Pairs: make(map[HashKey]HashPair)}, &HashMap{Pairs: make(map[HashKey]HashPair)}
	left.Pairs[key.HashKey()] = HashPair{Key: key, Value: left}
	right.Pairs[key.HashKey()] = HashPair{Key: key, Value: right}
	requireEqualValues(t, left, right, true)
	right.Pairs[key.HashKey()] = HashPair{Key: key, Value: &Unit{}}
	requireEqualValues(t, left, right, false)
}

func TestHashEqualityUsesKeyAndValue(t *testing.T) {
	key, other := &String{Value: "key"}, &String{Value: "other"}
	left := &HashMap{Pairs: map[HashKey]HashPair{key.HashKey(): {Key: key, Value: &Unit{}}}}
	right := &HashMap{Pairs: map[HashKey]HashPair{other.HashKey(): {Key: other, Value: &Unit{}}}}
	requireEqualValues(t, left, right, false)
	// A host can supply a malformed collision; hash identity alone is not enough.
	right.Pairs = map[HashKey]HashPair{key.HashKey(): {Key: other, Value: &Unit{}}}
	requireEqualValues(t, left, right, false)
	requireEqualValues(t, left, &HashMap{}, false)
}

type hostSlice []int

func (hostSlice) Type() ObjectType { return "HOST_SLICE" }
func (hostSlice) Inspect() string  { return "host slice" }

func TestEqualityRejectsInvalidHostOperands(t *testing.T) {
	for _, operands := range [][2]Object{
		{nil, &Unit{}},
		{arrayOf(&Float{Value: math.NaN()}), arrayOf(&Integer{})},
		{hostSlice{1}, hostSlice{1}},
	} {
		if _, err := EqualValues(operands[0], operands[1]); err == nil {
			t.Fatal("expected invalid host operand diagnostic")
		}
	}
}
