package object

import "testing"

func TestTupleInspectAndKind(t *testing.T) {
	one := &Tuple{Elements: []Object{&Integer{Value: 1}}}
	two := &Tuple{Elements: []Object{one, &Unit{}}}
	if one.Type() != TUPLE_OBJ {
		t.Fatal("incorrect tuple tag")
	}
	if one.Inspect() != "(1,)" {
		t.Fatal(one.Inspect())
	}
	if two.Inspect() != "((1,), ())" {
		t.Fatal(two.Inspect())
	}
}

func TestTupleStructuralEquality(t *testing.T) {
	one := &Tuple{Elements: []Object{&Integer{Value: 1}}}
	same := &Tuple{Elements: []Object{&Float{Value: 1}}}
	different := &Tuple{Elements: []Object{&Integer{Value: 2}}}
	array := &Array{Elements: one.Elements}
	for _, tc := range []struct {
		right Object
		equal bool
	}{
		{same, true}, {different, false}, {array, false},
		{&Tuple{Elements: []Object{one, same}}, false},
	} {
		equal, err := EqualValues(one, tc.right)
		if err != nil {
			t.Fatal(err)
		}
		if equal != tc.equal {
			t.Fatalf("comparison against %s: %v", tc.right.Inspect(), equal)
		}
	}
}
