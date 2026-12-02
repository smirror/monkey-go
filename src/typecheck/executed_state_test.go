package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestExecutedBindingWithoutTypeIsRejected(t *testing.T) {
	state := NewState(semantic.Options{Externals: []semantic.External{{Name: "host"}}})
	binding, ok := state.names.Lookup("host")
	if !ok {
		t.Fatal("missing host binding")
	}
	if _, err := state.WithExecutedBindings(map[ast.Symbol]uint64{binding.Symbol: uint64(binding.ID)}); err == nil {
		t.Fatal("runtime cell without a checked type was accepted")
	}
}
