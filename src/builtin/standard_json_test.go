package builtin

import (
	"encoding/json/jsontext"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"strings"
	"testing"
)

func jsonNull(t testing.TB) *object.Enum {
	t.Helper()
	var group types.NominalGroup
	v, err := group.Reserve("Value", types.Enum)
	if err != nil {
		t.Fatal(err)
	}
	pair := dataType(types.Tuple, types.Text, v)
	err = group.DefineEnum(v, []types.Variant{
		{Name: "Null"}, {Name: "Boolean", Payload: []*types.Type{types.Bool}},
		{Name: "Number", Payload: []*types.Type{types.Text}},
		{Name: "Text", Payload: []*types.Type{types.Text}},
		{Name: "List", Payload: []*types.Type{dataType(types.Array, v)}},
		{Name: "Object", Payload: []*types.Type{dataType(types.Array, pair)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := group.Seal(); err != nil {
		t.Fatal(err)
	}
	null, ok := object.NewEnum(v, "Null", nil)
	if !ok {
		t.Fatal("missing null")
	}
	return null
}

func TestJSONSizeLimits(t *testing.T) {
	null := jsonNull(t)
	decode := func(s string) object.Object { return decodeJSON(&object.String{Value: s}, null) }
	maxText := "\"" + strings.Repeat("a", maxDataBytes-2) + "\""
	maxList := "[" + strings.Repeat("0,", maxDataItems-2) + "0]"
	for _, text := range []string{maxText, maxList} {
		item, ok := decode(text).(*object.Result).Get()
		if !ok {
			t.Fatal("rejected limit")
		}
		serialized, ok := encodeJSON(item).(*object.Result).Get()
		if !ok || serialized.(*object.String).Value != text {
			t.Fatal("failed round trip at limit")
		}
	}
	typ, _, _ := null.Parts()
	bigList, _ := object.NewEnum(typ, "List", []object.Object{&object.Array{Elements: make([]object.Object, maxDataItems)}})
	escaped, _ := object.NewEnum(typ, "Text", []object.Object{&object.String{Value: strings.Repeat("\n", maxDataBytes/2)}})
	for _, got := range []object.Object{decode(maxText + " "), decode("[0," + maxList[1:]), encodeJSON(bigList), encodeJSON(escaped)} {
		if got.Inspect() != "Err(too_large)" {
			t.Fatal(got.Type())
		}
	}
}

func TestJSONHostBoundary(t *testing.T) {
	null := jsonNull(t)
	typ, _, _ := null.Parts()
	str := func(s string) object.Object { return &object.String{Value: s} }
	value := func(tag string, payload object.Object) object.Object {
		v, ok := object.NewEnum(typ, tag, []object.Object{payload})
		if !ok {
			t.Fatal(tag)
		}
		return v
	}
	other := jsonNull(t)
	for _, v := range []object.Object{
		value("Boolean", str("true")), value("List", str("[]")),
		value("Object", &object.Array{Elements: []object.Object{str("bad")}}),
		value("List", &object.Array{Elements: []object.Object{other}}),
		value("List", &object.Array{Elements: []object.Object{str("x")}}),
	} {
		if got := encodeJSON(v); got.Inspect() != "Err(invalid_json)" {
			t.Fatal(got)
		}
	}
	for _, s := range []string{"-", "123 4", " 1", "[]", "NaN"} {
		if got := encodeJSON(value("Number", str(s))); got.Inspect() != "Err(invalid_number)" {
			t.Fatal(s, got)
		}
	}
	if got := decodeJSON(str("0"), value("Number", str("0"))); got.Type() != object.ERROR_OBJ {
		t.Fatal(got)
	}
}

func TestJSONDuplicateNames(t *testing.T) {
	null := jsonNull(t)
	for _, s := range []string{`{"k":null,"k":true}`, `{"k":{},"\u006b":"v"}`} {
		if got := decodeJSON(&object.String{Value: s}, null); got.Inspect() != "Err(duplicate_key)" {
			t.Fatal(s, got)
		}
	}
}

func FuzzStandardJSON(f *testing.F) {
	null := jsonNull(f)
	for _, s := range []string{"", "null", "1 2", "\xff", `{"a":1,"a":2}`, `[true,null,1.0E+500,{"b":"🐒","a":"\n"}]`, `"\ud800"`, `[1,]`, strings.Repeat("[", 65) + "0" + strings.Repeat("]", 65)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got, ok := decodeJSON(&object.String{Value: s}, null).(*object.Result).Get()
		if !ok {
			switch got.Inspect() {
			case "too_deep", "too_large":
				return
			}
		}
		if ok != jsontext.Value(s).IsValid() {
			t.Fatalf("unexpected acceptance %v for %q", ok, s)
		}
		if ok {
			checkJSONRoundTrip(t, null, got)
		}
	})
}

func checkJSONRoundTrip(t *testing.T, null *object.Enum, got object.Object) {
	t.Helper()
	encoded, ok := encodeJSON(got).(*object.Result).Get()
	if !ok {
		t.Fatalf("encoding: %v", encoded)
	}
	again, ok := decodeJSON(encoded, null).(*object.Result).Get()
	if !ok {
		t.Fatalf("cannot read JSON output: %v", again)
	}
	same, err := object.EqualValues(again, got)
	if err != nil || !same {
		t.Fatalf("unstable JSON round trip: %v", err)
	}
}
