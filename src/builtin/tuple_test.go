package builtin

import (
	"monkey-go/src/object"
	"testing"
)

func TestTupleLookup(t *testing.T) {
	tuple := &object.Tuple{Elements: []object.Object{&object.Option{}, &object.String{Value: "text"}}}
	for _, tc := range []struct {
		index         int64
		raw, optional string
	}{
		{0, "None", "Some(None)"},
		{1, "text", "Some(text)"},
		{-1, "text", "Some(text)"},
		{-2, "None", "Some(None)"},
		{2, "None", "None"},
		{-3, "None", "None"},
	} {
		index := &object.Integer{Value: tc.index}
		if got := Index(tuple, index).Inspect(); got != tc.raw {
			t.Fatalf("index %d: %s", tc.index, got)
		}
		if got := Get(tuple, index).Inspect(); got != tc.optional {
			t.Fatalf("get %d: %s", tc.index, got)
		}
	}
}

func TestTupleLookupRejectsInvalidInputs(t *testing.T) {
	tuple := &object.Tuple{Elements: []object.Object{nil}}
	for _, index := range []object.Object{&object.Boolean{}, &object.Integer{}} {
		if _, ok := Index(tuple, index).(*object.Error); !ok {
			t.Fatal("invalid tuple lookup succeeded")
		}
	}
}
