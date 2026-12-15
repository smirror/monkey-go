package builtin

import (
	"bytes"
	"encoding/json/jsontext"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"strings"
)

type jsonWriter struct {
	*jsontext.Encoder
	layout    *types.Type
	remaining int
}

func encodeJSON(args ...object.Object) object.Object {
	root, ok := args[0].(*object.Enum)
	if !ok {
		return runtimeError("jsonEncode requires Value")
	}
	layout, _, _ := root.Parts()
	if !jsonLayout(layout) {
		return runtimeError("invalid JSON Value layout")
	}
	var out bytes.Buffer
	w := jsonWriter{jsontext.NewEncoder(&out), layout, maxDataItems}
	if err := w.write(root); err != nil {
		return jsonFailure(err)
	}
	text := bytes.TrimSuffix(out.Bytes(), []byte{'\n'})
	if len(text) > maxDataBytes {
		return dataError("too_large")
	}
	return Ok(&object.String{Value: string(text)})
}

func (w *jsonWriter) write(v object.Object) error {
	e, ok := v.(*object.Enum)
	if !ok {
		return errJSONValue
	}
	layout, tag, payload := e.Parts()
	if !types.Equal(layout, w.layout) {
		return errJSONValue
	}
	w.remaining--
	if w.remaining < 0 || w.OutputOffset() > maxDataBytes {
		return errJSONSize
	}
	return w.variant(tag, payload)
}

func (w *jsonWriter) variant(tag string, payload []object.Object) error {
	if tag == "Null" {
		return w.WriteToken(jsontext.Null)
	}
	if len(payload) != 1 {
		return errJSONValue
	}
	switch tag {
	case "Boolean":
		b, ok := payload[0].(*object.Boolean)
		if !ok {
			return errJSONValue
		}
		return w.WriteToken(jsontext.Bool(b.Value))
	case "Text", "Number":
		return w.text(payload[0], tag == "Number")
	case "List", "Object":
		return w.collection(payload[0], tag == "Object")
	}
	return errJSONValue
}

func (w *jsonWriter) text(value object.Object, number bool) error {
	s, ok := value.(*object.String)
	if !ok {
		return errJSONValue
	}
	if len(s.Value) > maxDataBytes {
		return errJSONSize
	}
	if !number {
		return w.WriteToken(jsontext.String(s.Value))
	}
	raw := jsontext.Value(s.Value)
	if raw.Kind() != jsontext.KindNumber || strings.TrimSpace(s.Value) != s.Value {
		return errJSONNumber
	}
	if err := w.WriteValue(raw); err != nil {
		return errJSONNumber
	}
	return nil
}

func (w *jsonWriter) collection(value object.Object, pairs bool) error {
	items, ok := value.(*object.Array)
	if !ok {
		return errJSONValue
	}
	if w.StackDepth() >= maxJSONDepth {
		return errJSONDepth
	}
	if items.Len() > w.remaining {
		return errJSONSize
	}
	start, end := jsontext.BeginArray, jsontext.EndArray
	if pairs {
		start, end = jsontext.BeginObject, jsontext.EndObject
	}
	if err := w.WriteToken(start); err != nil {
		return err
	}
	for i := range items.Len() {
		item, _ := items.At(int64(i))
		if pairs {
			if err := w.member(item); err != nil {
				return err
			}
			continue
		}
		if err := w.write(item); err != nil {
			return err
		}
	}
	return w.WriteToken(end)
}

func (w *jsonWriter) member(item object.Object) error {
	pair, ok := item.(*object.Tuple)
	if !ok || len(pair.Elements) != 2 {
		return errJSONValue
	}
	if err := w.text(pair.Elements[0], false); err != nil {
		return err
	}
	return w.write(pair.Elements[1])
}
