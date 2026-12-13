package vm

import (
	"monkey-go/src/bytecode"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func TestHashMapInstructions(t *testing.T) {
	p := programForTest(t,
		bytecode.Instruction{Op: bytecode.Constant},
		bytecode.Instruction{Op: bytecode.CheckHashKey},
		bytecode.Instruction{Op: bytecode.Constant, Arg: 1},
		bytecode.Instruction{Op: bytecode.Constant},
		bytecode.Instruction{Op: bytecode.CheckHashKey},
		bytecode.Instruction{Op: bytecode.Constant, Arg: 2},
		bytecode.Instruction{Op: bytecode.HashMap, Arg: 2},
		bytecode.Instruction{Op: bytecode.Halt},
	)
	p.Constants = append(p.Constants, bytecode.Literal{Kind: types.Integer, Integer: 20}, bytecode.Literal{Kind: types.Integer, Integer: 42})
	got := Run(p)
	h, ok := got.Value.(*object.HashMap)
	if len(got.Diagnostics) != 0 || !ok {
		t.Fatal(got)
	}
	key := (&object.Integer{Value: 1}).HashKey()
	if len(h.Pairs) != 1 || h.Pairs[key].Value.Inspect() != "42" {
		t.Fatal("duplicate key must retain last value")
	}
	empty := Run(programForTest(t, bytecode.Instruction{Op: bytecode.HashMap}, bytecode.Instruction{Op: bytecode.Halt}))
	if h, ok := empty.Value.(*object.HashMap); len(empty.Diagnostics) != 0 || !ok || len(h.Pairs) != 0 {
		t.Fatal(empty)
	}
}

func TestHashMapMalformedInstructions(t *testing.T) {
	halt := bytecode.Instruction{Op: bytecode.Halt}
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.CheckHashKey}, halt), "stack underflow")
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.HashMap, Arg: 1}, halt), "stack underflow")
	assertVMFailure(t, programForTest(t, bytecode.Instruction{Op: bytecode.HashMap, Arg: ^uint32(0)}, halt), "stack limit")
	// The invalid key is diagnosed before the following division by zero.
	p := programForTest(t,
		bytecode.Instruction{Op: bytecode.Constant, Arg: 1},
		bytecode.Instruction{Op: bytecode.CheckHashKey},
		bytecode.Instruction{Op: bytecode.Constant},
		bytecode.Instruction{Op: bytecode.Constant, Arg: 2},
		bytecode.Instruction{Op: bytecode.Binary, Arg: 3},
		bytecode.Instruction{Op: bytecode.HashMap, Arg: 1},
		halt,
	)
	p.Constants = append(p.Constants, bytecode.Literal{Kind: types.Float, Float: 1}, bytecode.Literal{Kind: types.Integer})
	assertVMFailure(t, p, "unusable as hash key")
	// A hand-encoded program may omit CheckHashKey. Construction must still
	// reject a non-hashable value rather than panic or accept it.
	p = programForTest(t, bytecode.Instruction{Op: bytecode.Constant, Arg: 1}, bytecode.Instruction{Op: bytecode.Constant}, bytecode.Instruction{Op: bytecode.HashMap, Arg: 1}, halt)
	p.Constants = append(p.Constants, bytecode.Literal{Kind: types.Float, Float: 1})
	assertVMFailure(t, p, "unusable as hash key")
	if m := (machine{}); m.hashMap(^uint32(0)) == nil {
		t.Fatal("internal oversized count accepted")
	}
	if _, failure := hashKey(nil); failure == nil {
		t.Fatal("missing key accepted")
	}
}
