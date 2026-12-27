package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestSliceResolvesAllBoundsInCallerScope(t *testing.T) {
	result := accepted(t, "let a=[1,2,3]; let lo=0; let hi=2; a[lo:hi]", nil)
	slice := expressionAt(result, 3).(*ast.SliceExpression)
	for i, expr := range []ast.Expression{slice.Left, slice.Start, slice.Stop} {
		binding := declarationAt(t, result, i)
		assertReference(t, result, expr.(*ast.Identifier), semantic.Reference{Binding: binding.ID, Access: semantic.GlobalAccess})
	}
	accepted(t, "let a=[1]; a[if(true){let lo=0;lo}else{0}:lo+1]; lo", nil)
	assertDiagnostic(t, "let a=[1]; a[missing:]", "identifier not found")
	assertDiagnostic(t, "let m=[1;2]; m[:,0:missing]", "identifier not found")
	accepted(t, "let m=[1;2]; let x=0; m[x:x,x:x]", nil)
}
