package evaluator

import "monkey-go/src/object"

func captureFieldSlot(parent object.Object, name string) (updateSlot, object.Object) {
	record, ok := parent.(*object.Record)
	if !ok {
		return updateSlot{}, newError("field update requires RECORD, got %s", parent.Type())
	}
	old, present := record.Get(name)
	if !present {
		return updateSlot{}, newError("unknown field %s", name)
	}
	if !validUpdateValue(old) {
		return updateSlot{}, newError("invalid stored value in update path")
	}
	return updateSlot{old: old, replace: func(value object.Object) object.Object {
		updated, _ := record.With(name, value)
		return updated
	}}, nil
}
