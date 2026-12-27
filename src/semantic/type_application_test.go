package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"strings"
	"testing"
)

func TestSpacedCallDiagnostic(t *testing.T) {
	for _, tc := range []struct {
		expr string
		hint bool
	}{
		{"id <i64>(42)", true}, {"id < i64 > (42)", true},
		{"id < missing > 42", false}, {"id > missing", false},
		{"id<missing > 42", false}, {"id < 0 > (42)", false},
	} {
		a := analyze(t, "fn id<T>(x:T)->T{x};"+tc.expr, nil)
		got := len(a.Diagnostics) != 0 && strings.Contains(a.Diagnostics[0].Message, "space before '<'")
		if got != tc.hint {
			t.Errorf("%s: %v", tc.expr, a.Diagnostics)
		}
	}
}

func TestResolveExplicitTypeApplication(t *testing.T) {
	result := accepted(t, "let f = fn<T>(lazy x: T) -> T { x }; f<i64>(1)", nil)
	call := expressionAt(result, 1).(*ast.CallExpression)
	index := call.Function.(*ast.IndexExpression)
	if !result.TypeApplications[index] {
		t.Fatal("known function did not select the type alternative")
	}
	if index.Index != nil {
		t.Fatal("type name resolved as a runtime value")
	}
	if got := result.Calls[call].Arguments[0].Mode; got != semantic.ByName {
		t.Fatalf("call mode = %v, want lazy", got)
	}
}

func TestResolveAmbiguousValueIndex(t *testing.T) {
	result := accepted(t, "let a = [fn(x) { x }]; let i = 0; a[i](1)", nil)
	call := expressionAt(result, 2).(*ast.CallExpression)
	index := call.Function.(*ast.IndexExpression)
	if result.TypeApplications[index] {
		t.Fatal("value indexing selected type application")
	}
	name := index.Index.(*ast.Identifier)
	if result.References[name].Binding != declarationAt(t, result, 1).ID {
		t.Fatal("ordinary index did not resolve its value name")
	}
}

func TestIndexPropagationBoundary(t *testing.T) {
	assertDiagnostic(t, "let box=0; let i=0; let mut f=fn(x){x}; f(box.values[i?]())", "failure propagation requires a function boundary")
}

func TestLegacyCallHint(t *testing.T) {
	assertDiagnostic(t, "fn id<T>(x:T)->T{x}; id[i64](42)", "use <...>")
}

func TestResolveTypeOnlyBracketWithoutValueFallback(t *testing.T) {
	result := accepted(t, "let a = [1]; a<i64 | None,String>(1)", nil)
	index := expressionAt(result, 1).(*ast.CallExpression).Function.(*ast.IndexExpression)
	if !result.TypeApplications[index] {
		t.Fatal("type-only bracket was treated as a value index")
	}
}

func TestMemberShorthandKeepsValueCapturesSeparate(t *testing.T) {
	for _, arg := range []string{"[i]", "[i;]", "(i,i?)", "{i:[i]}", "i[i]", "i.T"} {
		t.Run(arg, func(t *testing.T) {
			result := accepted(t, "let mut i=0; let box=0; let f=fn(){box.values["+arg+"]()}", nil)
			fn := functionAt(result, 2)
			frame := result.Frames[result.Functions[fn]]
			i := declarationAt(t, result, 0)
			call := fn.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
			index := call.Function.(*ast.IndexExpression)
			if result.MemberBrackets[index] {
				t.Fatal("unexpected type alternative")
			}
			assertCapture(t, frame, semantic.Capture{Binding: i.ID, ByCell: true})
		})
	}
}

func TestMacroCoordinatesWithCallsKeepValueSemantics(t *testing.T) {
	result := accepted(t, `let box=0; let f=fn(){42}; let at=macro(x){box.values[{x:x}]()}; at(f())`, nil)
	if len(result.MemberBrackets) != 0 {
		t.Fatal("call in coordinate treated as type syntax")
	}
}
