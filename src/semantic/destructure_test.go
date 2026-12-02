package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestDestructureResolutionAndDistinctCells(t *testing.T) {
	result := accepted(t, "let x=1; let mut (x,y)=(x,2); x+=y", nil)
	stmt := result.Program.Statements[1].(*ast.DestructureStatement)
	binders := stmt.Pattern.Binders()
	init := stmt.Value.(*ast.TupleLiteral).Elements[0].(*ast.Identifier)
	old := declarationAt(t, result, 0)
	if result.References[init].Binding != old.ID {
		t.Fatal("initializer saw new binding")
	}
	x := result.Declarations[binders[0]]
	y := result.Declarations[binders[1]]
	if x == y || x == old.ID {
		t.Fatal("declaration IDs not distinct")
	}
	for _, id := range []semantic.BindingID{x,y} {
		if result.Bindings[id].Kind != semantic.GlobalBinding {
			t.Fatal("missing global binding")
		}
		if !result.Bindings[id].Mutable {
			t.Fatal("mutable declaration lost")
		}
	}
}

func TestDestructuredCallableSignature(t *testing.T) {
	for _, source := range []string{
		"let (f,_)=(fn[T](lazy x:T)->T{x},true); f[i64](42)",
		"let mut (f,_): Tuple[fn[T](lazy T)->T,Bool]=(fn[U](lazy x:U)->U{x},true); f[i64](42)",
	} {
		t.Run(source, func(t *testing.T) {
			result := accepted(t, source, nil)
			call := expressionAt(result, 1).(*ast.CallExpression)
			if !result.TypeApplications[call.Function.(*ast.IndexExpression)] {
				t.Fatal("type application lost")
			}
			if result.Calls[call].Arguments[0].Mode != semantic.ByName {
				t.Fatal("lazy argument mode lost")
			}
		})
	}
}


func TestExpandedDuplicateDestructureIsRejected(t *testing.T) {
	assertDiagnostic(t, "let m = macro(a: ident, b: ident) { let (a,b)=(1,2); }; m(x,x)", "duplicate pattern binding: x")
}
