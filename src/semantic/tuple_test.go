package semantic_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestTupleResolvesEachElementAndClosureCapture(t *testing.T) {
	result := accepted(t, "let a = 1; let b = true; let f = fn() { (a, b) }; f()", nil)
	fn := functionAt(result, 2)
	tuple := fn.Body.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.TupleLiteral)
	frame := result.Frames[result.Functions[fn]]
	for i, element := range tuple.Elements {
		id := declarationAt(t, result, i).ID
		name := element.(*ast.Identifier)
		if result.References[name].Binding != id {
			t.Fatal("tuple element not resolved")
		}
		if _, ok := frame.Captures[id]; !ok {
			t.Fatal("tuple element capture missing")
		}
	}
}
