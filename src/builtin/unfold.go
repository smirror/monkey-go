package builtin

import "monkey-go/src/object"

// Unfold captures an immutable seed. Each traversal gets its own state,
// while the callback retains the same lexical cells as map and filter.
func Unfold(resolve ResolveCallback, args ...object.Object) object.Object {
	if len(args) != 2 {
		return runtimeError("Iterator.unfold requires a seed and a step function")
	}
	step, err := resolve(args[1], 1)
	if err != nil {
		return err
	}
	return object.NewIteratorPlan(unfoldSource{args[0], step})
}

type unfoldSource struct {
	state object.Object
	step  Callback
}

func (source unfoldSource) Iterator() object.Iterator {
	return &source
}

func (cursor *unfoldSource) Next() (object.Object, bool) {
	if cursor.step == nil {
		return nil, false
	}
	result := cursor.step(cursor.state)
	switch v := result.(type) {
	case *object.Error:
		return cursor.stop(v)
	case *object.Option:
		payload, present := v.Get()
		if !present {
			return cursor.stop(nil)
		}
		pair, ok := payload.(*object.Tuple)
		if ok && validUnfoldPair(pair) {
			cursor.state = pair.Elements[1]
			return pair.Elements[0], true
		}
	}
	return cursor.stop(runtimeError("Iterator.unfold step must return None or Some((item, nextState))"))
}

func validUnfoldPair(pair *object.Tuple) bool {
	if len(pair.Elements) != 2 {
		return false
	}
	for _, v := range pair.Elements {
		if v == nil || v.Type() == object.NULL_OBJ {
			return false
		}
	}
	return true
}

func (cursor *unfoldSource) stop(failure *object.Error) (object.Object, bool) {
	cursor.step = nil
	cursor.state = nil
	if failure != nil {
		return failure, true
	}
	return nil, false
}
