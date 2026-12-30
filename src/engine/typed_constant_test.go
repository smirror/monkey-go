package engine

import (
	"bytes"
	"monkey-go/src/object"
	"monkey-go/src/types"
	"testing"
)

func TestTypedConstantsAndValueSemantics(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "const n=6*7; n", "42")
	executeTypedWant(t, s, "const rate:f64=2; rate", "2.0")
	executeTypedWant(t, s, "const data:Array<f64>=[rate,3]; data", "[2.0, 3.0]")
	executeTypedWant(t, s, "let mut copy=data; copy[0]=99; copy", "[99.0, 3.0]")
	executeTypedWant(t, s, "data", "[2.0, 3.0]")
	executeTypedWant(t, s, "const m:Matrix<i64>=[n,2;3,4]; m", "[42, 2; 3, 4]")
	executeTypedWant(t, s, "const cond=if (false){1/0}else{n}; cond", "42")
	executeTypedWant(t, s, "const flag=false && (1/0==0); flag", "false")
	executeTypedWant(t, s, "const s=\"a\"+\"b\"; s", "ab")
	executeTypedWant(t, s, "const eq=[1,2]==[1,2]; eq", "true")
	executeTypedWant(t, s, "let f=fn()->i64{const local=n+1;local}; f()", "43")
	executeTypedWant(t, s, "const n=n+1; n", "43")
	executeTypedWant(t, s, "f()", "43")
	typedFailureWant(t, s, "local", "identifier not found")
	typedFailureWant(t, s, "data[0]=2", "immutable binding")
}

func TestConstantCheckIsTransactional(t *testing.T) {
	var out bytes.Buffer
	s := NewSession(Options{Typed: true, Stdout: &out})
	executeTypedWant(t, s, "let mut n=1; const base=2; base", "2")
	typedFailureWant(t, s, "print(99); n=2; const base=3; const invalid=1/0", "constant evaluation: division by zero")
	if out.Len() != 0 {
		t.Fatal("constant error ran effects")
	}
	executeTypedWant(t, s, "n", "1")
	executeTypedWant(t, s, "base", "2")
	typedFailureWant(t, s, "invalid", "identifier not found")
	typedFailureWant(t, s, "const unexecuted=9; 1/0; const skipped=10", "division by zero")
	executeTypedWant(t, s, "const next=unexecuted+1; next", "10")
	typedFailureWant(t, s, "skipped", "identifier not found")
	executeTypedWant(t, s, "let base=7; base", "7")
	typedFailureWant(t, s, "const notConst=base", "previously declared constants")
}

func TestConstantMacroAndAnalysisBoundary(t *testing.T) {
	s := NewSession(Options{Typed: true})
	executeTypedWant(t, s, "let twice=macro(x){x+x}; const x=twice(21); x", "42")
	executeTypedWant(t, s, "let make=macro(name:ident){const name=7;}; make(exported)", "7")
	executeTypedWant(t, s, "const next=exported+1; next", "8")
	typedFailureWant(t, s, "const noMacro=macro(){42}", "not allowed in a constant expression")
	typedFailureWant(t, s, "noMacro()", "identifier not found")
	typedFailureWant(t, NewSession(Options{}), "const x=42", "const declarations require static checking")
	a := NewTypeSession()
	assertTypeSession(t, a, "const x=40", types.I64)
	assertTypeSession(t, a, "const y=x+2", types.I64)
	rejectTypeSession(t, a, "const x=1/0", "constant evaluation")
	assertTypeSession(t, a, "const z=x+2", types.I64)
}

func TestConstantSnapshotIsSeparateFromRuntimeObjects(t *testing.T) {
	s := NewSession(Options{Typed: true})
	result := executeTypedWant(t, s, "const n=1; n", "1")
	// Hosts can mutate an exposed object. Do not let it alter the static
	// constant value used by the next submission's compile-time evaluation.
	result.Value.(*object.Integer).Value = 99
	executeTypedWant(t, s, "const folded=n+1; folded", "2")
}
