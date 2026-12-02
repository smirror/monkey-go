package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestReturnedCallableResolvesTypeApplication(t *testing.T) {
	source := "let make = fn()->fn[T](lazy T)->T { fn[U](lazy x: U)->U { x } }; let f = make(); f[i64](42)"
	result := accepted(t, source, nil)
	call := expressionAt(result, 2).(*ast.CallExpression)
	if !result.TypeApplications[call.Function.(*ast.IndexExpression)] {
		t.Fatal("returned callable was treated as a value index")
	}
	if result.Calls[call].Arguments[0].Mode != semantic.ByName {
		t.Fatal("returned callable lost its lazy mode")
	}
}

func TestExplicitFactoryRetainsResultSignature(t *testing.T) {
	source := "let make = fn[T](x: T)->fn[U](U)->T { fn[U](y: U)->T { x } }; let f = make[i64](1); f[String](\"x\")"
	result := accepted(t, source, nil)
	call := expressionAt(result, 2).(*ast.CallExpression)
	if !result.TypeApplications[call.Function.(*ast.IndexExpression)] {
		t.Fatal("explicit factory call lost result signature")
	}
	if result.Calls[call].Arguments[0].Mode != semantic.Eager {
		t.Fatal("returned callable lost eager mode")
	}
}

func TestNestedCallAnnotationCarriesMode(t *testing.T) {
	source := "let run = fn(f: fn()->fn(lazy i64)->i64) { f()(42) };"
	result := accepted(t, source, nil)
	outer := functionAt(result, 0)
	call := outer.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if result.Calls[call].Arguments[0].Mode != semantic.ByName {
		t.Fatal("nested annotated call lost deferred frame")
	}
}

func TestReturnedNonCallableRetainsIndexing(t *testing.T) {
	source := "let make = fn()->Array[i64] { [1] }; let a = make(); let i = 0; a[i](1)"
	result := accepted(t, source, nil)
	call := expressionAt(result, 3).(*ast.CallExpression)
	index := call.Function.(*ast.IndexExpression)
	if result.TypeApplications[index] {
		t.Fatal("ordinary indexing selected type application")
	}
}

func TestUnannotatedAndMutableFactoriesStayConservative(t *testing.T) {
	for _, source := range []string{
		"let make = fn() { fn(lazy x) { x } }; let f = make(); f(1)",
		"let make = fn()->fn(lazy i64)->i64 { fn(lazy x: i64)->i64 { x } }; let mut f = make(); f(1)",
	} {
		t.Run(source, func(t *testing.T) {
			result := accepted(t, source, nil)
			call := expressionAt(result, 2).(*ast.CallExpression)
			if result.Calls[call].Arguments[0].Mode != semantic.UnresolvedMode {
				t.Fatal("unproven signature became fixed")
			}
		})
	}
}


func TestIndexedValueAliasHasUnknownCallableMode(t *testing.T) {
	result := accepted(t, "let values = [fn(lazy x) { x }]; let f = values[0]; f(42)", nil)
	call := expressionAt(result, 2).(*ast.CallExpression)
	if result.Calls[call].Arguments[0].Mode != semantic.UnresolvedMode {
		t.Fatal("value indexing invented a callable signature")
	}
}
