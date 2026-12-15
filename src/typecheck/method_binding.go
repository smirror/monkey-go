package typecheck

import (
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// MethodBinding resolves an exported method to its defining lexical
// binding. The signature includes self only for a quantified template.
func (s *State) MethodBinding(method types.ModuleMethod) semantic.BindingID {
	key := methodKey{types.MethodReceiverKey(method.Receiver), method.Name}
	id := s.methods[key]
	fn := s.bindings[id]
	if id == 0 || !types.Equal(types.MethodReceiver(fn), method.Receiver) {
		return 0
	}
	if fn.Kind() != types.Quantified {
		fn = boundMethodSignature(fn)
	}
	if !types.Equal(fn, method.Signature) {
		return 0
	}
	return id
}
