package vm

import (
	"fmt"
	"monkey-go/src/bytecode"
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
)

// Checking the key before evaluating its value is important even
// when the bytecode was not produced by the checked compiler.
func (m *machine) checkHashKey() *object.Error {
	if len(m.stack) == 0 {
		return invalid("stack underflow: hash key requires a value")
	}
	_, failure := hashKey(m.stack[len(m.stack)-1])
	return failure
}

func hashKey(value object.Object) (object.HashKey, *object.Error) {
	key, ok := value.(object.Hashable)
	if !ok {
		if value == nil {
			return object.HashKey{}, invalid("missing hash key")
		}
		return object.HashKey{}, &object.Error{
			Kind: diagnostic.Runtime, Message: fmt.Sprintf("unusable as hash key: %s", value.Type()),
		}
	}
	return key.HashKey(), nil
}

func (m *machine) hashMap(count uint32) *object.Error {
	// Bound the count before multiplying to prevent unsigned wraparound.
	if count > bytecode.MaxStack/2 {
		return invalid("hash map operand exceeds stack limit")
	}
	values, failure := m.take(count * 2)
	if failure != nil {
		return failure
	}
	pairs := make(map[object.HashKey]object.HashPair, int(count))
	for i := 0; i < len(values); i += 2 {
		key, failure := hashKey(values[i])
		if failure != nil {
			return failure
		}
		pairs[key] = object.HashPair{Key: values[i], Value: values[i+1]}
	}
	return m.push(&object.HashMap{Pairs: pairs})
}
