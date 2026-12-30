package object

import (
	"monkey-go/src/types"
	"slices"
)

// Mutable-element descriptors are erased from ordinary Array and
// other structural runtime values. The checker proves their complete
// invariant base type; this boundary checks the runtime representation,
// nominal layouts and callable signatures without walking/copying data.
// Like NewRecord, host callers must supply payloads of the checked type.
func definedPayloadMatches(base *types.Type, value Object) bool {
	if value == nil {
		return false
	}
	if base.Kind() == types.Union {
		return slices.ContainsFunc(base.Arguments(), func(t *types.Type) bool {
			return definedPayloadMatches(t, value)
		})
	}
	if typ := ScalarDescriptor(value); typ != nil {
		return types.Equal(base, typ)
	}
	return nonScalarPayloadMatches(base, value)
}

func (f *Function) CallableSignature() *types.Type { return f.Signature }

func nonScalarPayloadMatches(base *types.Type, value Object) bool {
	switch v := value.(type) {
	case *Record:
		return !v.layout.IsModuleNamespace() && types.Equal(base, v.layout)
	case *Enum:
		return types.Equal(base, v.layout)
	case *DynamicValue:
		return base.Kind() == types.Dynamic && v.Contract().Includes(base.DynamicContract())
	case interface{ CallableSignature() *types.Type }:
		return types.Equal(base, v.CallableSignature())
	case *Builtin:
		return base.Kind() == types.Function
	default:
		return structuralPayloadMatches(base, value)
	}
}

var structuralPayloadKinds = map[ObjectType]types.Kind{
	ARRAY_OBJ: types.Array, HASHMAP_OBJ: types.HashMap, TUPLE_OBJ: types.Tuple,
	MATRIX_OBJ: types.Matrix, TENSOR_OBJ: types.Tensor,
	RANGE_OBJ: types.Range, RESULT_OBJ: types.Result, OPTION_OBJ: types.Option,
	UNIT_OBJ: types.Unit, "ITERATOR": types.Iterator, "STREAM": types.Stream,
}

func structuralPayloadMatches(base *types.Type, value Object) bool {
	if base.Kind() == types.None {
		v, ok := value.(*Option)
		if !ok {
			return false
		}
		_, present := v.Get()
		return !present
	}
	if base.Kind() == types.Tuple {
		v, ok := value.(*Tuple)
		return ok && len(v.Elements) == len(base.Arguments())
	}
	kind, ok := structuralPayloadKinds[value.Type()]
	return ok && kind == base.Kind()
}
