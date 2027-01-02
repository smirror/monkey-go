package bytecode

import "monkey-go/src/methods"

type MemberSpec struct {
	Name  string
	Arity uint32 // receiver included
}

var collectionMembers = [...]MemberSpec{
	{"iter", 1}, {"take", 2}, {"collect", 1}, {"entries", 1},
	{"keys", 1}, {"values", 1}, {"len", 1}, {"get", 2},
	{methods.Map, methods.TransformArity}, {methods.Filter, methods.TransformArity}, {"push", 2},
	{"isSome", 1}, {"unwrapOr", 2}, {"isOk", 1}, {"errorValue", 1}, {"next", 1}, {"close", 1},
	{"shape", 1}, {"rank", 1}, {"size", 1}, {"transpose", 1}, {"sliceAxis", 4},
	{"flatten", 1}, {"toMatrix", 1}, {"toArray", 1},
	{"first", 1}, {"last", 1}, {"rest", 1}, {"reverse", 1}, {"sort", 1},
	{"andThen", 2}, {"orElse", 2},
	{"contains", 2}, {"startsWith", 2}, {"endsWith", 2}, {"split", 2},
	{"replace", 3}, {"trim", 1}, {"upper", 1}, {"lower", 1},
	{"slice", 3},           // bracket syntax with omitted bounds filled in by the compiler
	{"Iterator.unfold", 2}, // seed and step, no runtime receiver
	{"format", 2}, {"use", 2},
	{"remove", 2}, {"merge", 2},
	{"enumerate", 1}, {"zip", 2}, {"flatMap", 2},
	{"matrixSlice", 5}, // receiver, row start/stop, column start/stop
	{"mapErr", 2}, {"fold", 3}, {"find", 2}, {"any", 2}, {"all", 2},
}

func CollectionMemberSpec(operand uint32) (MemberSpec, bool) {
	index, arity := operand&0xffff, operand>>16
	if index >= uint32(len(collectionMembers)) {
		return MemberSpec{}, false
	}
	spec := collectionMembers[index]
	if arity == 0 {
		return spec, true
	}
	if !spec.acceptsArity(arity) {
		return MemberSpec{}, false
	}
	spec.Arity = arity
	return spec, true
}

func CollectionMemberOperand(name string) (uint32, MemberSpec, bool) {
	for i, spec := range collectionMembers {
		if spec.Name == name {
			return uint32(i), spec, true
		}
	}
	return 0, MemberSpec{}, false
}

// The default arity keeps the original encoding. Only overloaded members
// can override it, and the receiver counts as the first operand.
func (s MemberSpec) acceptsArity(arity uint32) bool {
	switch s.Name {
	case "get":
		return arity > 2 && arity <= MaxStack
	case "transpose", "sort":
		return arity == 2
	default:
		return false
	}
}

func MemberCallOperand(name string, arity uint32) (uint32, bool) {
	index, spec, ok := CollectionMemberOperand(name)
	if !ok {
		return 0, false
	}
	if arity == spec.Arity {
		return index, true
	}
	return index | arity<<16, spec.acceptsArity(arity)
}
