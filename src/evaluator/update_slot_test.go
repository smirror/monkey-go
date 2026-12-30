package evaluator

import (
	"monkey-go/src/object"
	"testing"
)

func TestIndexedSlotsRejectInvalidHostPayloads(t *testing.T) {
	array := &object.Array{Elements: []object.Object{nil}}
	if _, failure := indexedSlot(array, &object.Integer{}, false); failure == nil {
		t.Fatal("invalid array payload accepted")
	}
	key := &object.String{Value: "x"}
	hash := &object.HashMap{Pairs: map[object.HashKey]object.HashPair{key.HashKey(): {Key: key, Value: &object.Null{}}}}
	if _, failure := indexedSlot(hash, key, true); failure == nil {
		t.Fatal("invalid map payload accepted")
	}
}

func TestInsertionIntoNilHostMap(t *testing.T) {
	hash := &object.HashMap{}
	key := &object.String{Value: "x"}
	slot, failure := hashUpdateSlot(hash, key, true)
	if failure != nil {
		t.Fatal(failure)
	}
	result := slot.replace(&object.Integer{Value: 42}).(*object.HashMap)
	if len(hash.Pairs) != 0 {
		t.Fatal("mutated input")
	}
	if result.Pairs[key.HashKey()].Value.Inspect() != "42" {
		t.Fatal("missing insertion")
	}
}
