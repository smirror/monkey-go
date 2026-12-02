package typecheck_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/engine"
	"monkey-go/src/typecheck"
	"testing"
)

func TestLowerDestructurePreservesEveryBindingIdentity(t *testing.T) {
	checked := engine.AnalyzeTypes("lower.mk", "let (x,(y,_)): Tuple[f64,Tuple[String,Bool]]=(42,(\"text\",true));")
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	program, err := typecheck.LowerInterpreter(checked)
	if err != nil {
		t.Fatal(err)
	}
	original := checked.Analysis.Program.Statements[0].(*ast.DestructureStatement)
	lowered := program.Statements[0].(*ast.DestructureStatement)
	assertDestructureIdentity(t, checked, original, lowered)
	if original.Annotation == nil {
		t.Fatal("original annotation was erased")
	}
	if len(original.ResolvedBindings) != 0 {
		t.Fatal("original declaration was modified")
	}
	if lowered.Annotation != nil {
		t.Fatal("annotation survived lowering")
	}
	literal := lowered.Value.(*ast.TupleLiteral).Elements[0].(*ast.FloatLiteral)
	if literal.Value != 42 {
		t.Fatal("numeric fitting was lost")
	}
}

func assertDestructureIdentity(t *testing.T, checked *typecheck.Result, original, lowered *ast.DestructureStatement) {
	t.Helper()
	binders := original.Pattern.Binders()
	if len(lowered.ResolvedBindings) != len(binders) {
		t.Fatal("incorrect lowered binding count")
	}
	for _, binder := range binders {
		want := uint64(checked.Analysis.Declarations[binder])
		if want == 0 {
			t.Fatal("missing checked declaration")
		}
		if got := lowered.ResolvedBindings[binder.Symbol()]; got != want {
			t.Fatalf("binding %s: got %d, want %d", binder.Value, got, want)
		}
	}
}
