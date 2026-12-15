package types

// Only closed receivers can register these existing, eager operations.
// A matching signature alone never supplies an impl to a caller.
func IntrinsicReceiver(t *Type) bool {
	switch t.Kind() {
	case String, Range, Array, HashMap, Tuple:
		return true
	}
	return false
}

func intrinsicResult(t *Type, name string) *Type {
	switch name {
	case "len":
		switch t.Kind() {
		case String, Array, HashMap, Tuple:
			return I64
		}
	case "iter":
		var element *Type
		switch t.Kind() {
		case String:
			element = Text
		case Range:
			element = I64
		case Array:
			element = t.args[0]
		default:
			return nil
		}
		result, _ := Apply(Iterator, element)
		return result
	}
	return nil
}

// ValidIntrinsicImpl checks the complete bound signature at declarations,
// module boundaries and dynamic packing. All supported methods are nullary.
func ValidIntrinsicImpl(t *Type, contract *Interface) bool {
	if contract == nil || len(contract.methods) == 0 {
		return false
	}
	if !IntrinsicReceiver(t) || !Concrete(t) {
		return false
	}
	for _, method := range contract.methods {
		if len(method.Signature.params) != 0 {
			return false
		}
		if !Equal(intrinsicResult(t, method.Name), method.Signature.args[0]) {
			return false
		}
	}
	return true
}
