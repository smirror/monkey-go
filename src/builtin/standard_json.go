package builtin

import (
	"encoding/json/jsontext"
	"errors"
	"io"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"strings"
)

// The nominal Value type belongs to this checked import. The private
// primitives receive it through a typed argument, never a global registry.
func jsonPrimitive(name string, fn object.BuiltinFunction, result *types.Type, inputs ...*types.Type) StandardFunction {
	f := primitive("std:json", name, fn, resultOf(result), inputs...)
	poly, err := types.Quantify([]*types.Type{jsonValueType}, f.Signature)
	if err != nil {
		panic(err)
	}
	f.Signature = poly
	return f
}

func decodeJSON(args ...object.Object) object.Object {
	text, failure := inputText(args[0])
	if failure != nil {
		return failure
	}
	prototype, ok := args[1].(*object.Enum)
	if !ok {
		return runtimeError("jsonDecode requires a Value prototype")
	}
	layout, name, _ := prototype.Parts()
	if name != "Null" || !jsonLayout(layout) {
		return runtimeError("invalid JSON Value layout")
	}
	r := jsonReader{jsontext.NewDecoder(strings.NewReader(text)), layout, maxDataItems}
	value, err := r.read()
	if err != nil {
		return jsonFailure(err)
	}
	if _, err = r.ReadToken(); err != io.EOF {
		return dataError("invalid_json")
	}
	return Ok(value)
}

func jsonLayout(t *types.Type) bool {
	if t.Kind() != types.Enum || t.EnumName() != "Value" {
		return false
	}
	pair := dataType(types.Tuple, types.Text, t)
	for name, typ := range map[string]*types.Type{
		"Boolean": types.Bool, "Number": types.Text, "Text": types.Text,
		"List": dataType(types.Array, t), "Object": dataType(types.Array, pair),
	} {
		_, payload, ok := t.VariantIndex(name)
		if !ok || len(payload) != 1 || !types.Equal(payload[0], typ) {
			return false
		}
	}
	_, payload, ok := t.VariantIndex("Null")
	return ok && len(payload) == 0
}

const maxJSONDepth = 64

var (
	errJSONDepth  = errors.New("too_deep")
	errJSONSize   = errors.New("too_large")
	errJSONNumber = errors.New("invalid_number")
	errJSONValue  = errors.New("invalid_json")
)

func jsonFailure(err error) object.Object {
	if errors.Is(err, jsontext.ErrDuplicateName) {
		return dataError("duplicate_key")
	}
	switch err {
	case errJSONDepth, errJSONSize, errJSONNumber:
		return dataError(err.Error())
	}
	return dataError("invalid_json")
}

type jsonReader struct {
	*jsontext.Decoder
	layout    *types.Type
	remaining int
}

func (r *jsonReader) read() (object.Object, error) {
	token, err := r.ReadToken()
	if err != nil {
		return nil, err
	}
	r.remaining--
	if r.remaining < 0 {
		return nil, errJSONSize
	}
	if r.StackDepth() > maxJSONDepth {
		return nil, errJSONDepth
	}
	return r.token(token)
}

func (r *jsonReader) token(token jsontext.Token) (object.Object, error) {
	switch token.Kind() {
	case jsontext.KindNull:
		return r.value("Null")
	case jsontext.KindFalse, jsontext.KindTrue:
		return r.value("Boolean", &object.Boolean{Value: token.Bool()})
	case jsontext.KindString:
		return r.value("Text", &object.String{Value: token.String()})
	case jsontext.KindNumber:
		return r.value("Number", &object.String{Value: token.String()})
	case jsontext.KindBeginArray:
		return r.collection("List", jsontext.KindEndArray)
	case jsontext.KindBeginObject:
		return r.collection("Object", jsontext.KindEndObject)
	}
	return nil, errJSONValue
}

func (r *jsonReader) value(name string, args ...object.Object) (object.Object, error) {
	v, valid := object.NewEnum(r.layout, name, args)
	if !valid {
		return nil, errJSONValue
	}
	return v, nil
}

func (r *jsonReader) collection(name string, end jsontext.Kind) (object.Object, error) {
	var items []object.Object
	for r.PeekKind() != end {
		var key *object.String
		if end == jsontext.KindEndObject {
			t, err := r.ReadToken()
			if err != nil {
				return nil, err
			}
			key = &object.String{Value: t.String()}
		}
		item, err := r.read()
		if err != nil {
			return nil, err
		}
		if key != nil {
			item = &object.Tuple{Elements: []object.Object{key, item}}
		}
		items = append(items, item)
	}
	if _, err := r.ReadToken(); err != nil {
		return nil, err
	}
	return r.value(name, &object.Array{Elements: items})
}
