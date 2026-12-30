package builtin

import (
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func TestDefinedScalarConversionLayers(t *testing.T) {
	email, _ := types.NewDefined("Email", types.Text)
	verified, _ := types.NewDefined("Verified", email)
	raw := stringValue("a")
	a := ConvertScalar(email, raw)
	b := ConvertScalar(verified, a)
	assertValue(t, b, object.DEFINED_OBJ, "Verified(Email(a))")
	if ConvertScalar(email, b) != a || ConvertScalar(verified, b) != b {
		t.Fatal("immediate identity conversion failed")
	}
	if ConvertScalar(types.Text, a) != raw {
		t.Fatal("String unwrap failed")
	}
	if _, ok := ConvertScalar(verified, raw).(*object.Error); !ok {
		t.Fatal("skipped nominal layer")
	}
	if _, ok := ConvertScalar(types.Text, b).(*object.Error); !ok {
		t.Fatal("skipped nominal layer")
	}
}

func TestBoolConversionIdentity(t *testing.T) {
	flag, _ := types.NewDefined("Flag", types.Bool)
	raw := &object.Boolean{Value: true}
	v := ConvertScalar(flag, raw)
	if ConvertScalar(types.Bool, v) != raw || ConvertScalar(types.Bool, raw) != raw {
		t.Fatal("Bool identity")
	}
	assertError(t, ConvertScalar(types.Bool, intIndex(1)), "cannot convert INTEGER to BOOLEAN")
}
func TestCanonicalDefinedScalarKeyOrder(t *testing.T) {
	flag, _ := types.NewDefined("Flag", types.Bool)
	email, _ := types.NewDefined("Email", types.Text)
	verified, _ := types.NewDefined("Verified", email)
	a := ConvertScalar(email, stringValue("z"))
	b := ConvertScalar(email, stringValue("a"))
	c := ConvertScalar(verified, b)
	f := ConvertScalar(flag, &object.Boolean{})
	values := []object.Object{a, c, stringValue("z"), f, b, &object.Boolean{Value: true}}
	h := &object.HashMap{Pairs: make(map[object.HashKey]object.HashPair)}
	for i, key := range values {
		h.Pairs[key.(object.Hashable).HashKey()] = object.HashPair{Key: key, Value: intIndex(int64(i))}
	}
	assertValue(t, Keys(h), object.ARRAY_OBJ, "[true, Flag(false), z, Email(a), Email(z), Verified(Email(a))]")
	assertValue(t, Values(h), object.ARRAY_OBJ, "[5, 3, 2, 4, 0, 1]")
}
