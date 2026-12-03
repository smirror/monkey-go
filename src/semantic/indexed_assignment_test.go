package semantic_test

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"testing"
)

func TestIndexedAssignmentResolution(t *testing.T){
	result:=accepted(t,"let mut a=[[1]]; let i=0; a[i, i]+=2",nil)
	node:=expressionAt(result,2).(*ast.InfixExpression)
	path:=ast.AssignmentPathOf(node.Left)
	root:=declarationAt(t,result,0)
	assertReference(t,result,path.Root,semantic.Reference{Binding:root.ID,Access:semantic.GlobalAccess,Use:semantic.ReadWrite})
	index:=declarationAt(t,result,1)
	for _,step:=range path.Indices{
		assertReference(t,result,step.(*ast.Identifier),semantic.Reference{Binding:index.ID,Access:semantic.GlobalAccess,Use:semantic.Read})
	}
}

func TestImmutableIndexedRootRejected(t *testing.T){
	assertDiagnostic(t,"let a=[1]; a[0]=2","cannot assign to immutable binding")
}

func TestSubscriptCoordinateScope(t *testing.T) {
	assertDiagnostic(t, "let m=[[1]]; m[9, if (true) { let i=0; i } else { 0 }]; i", "path-dependent binding: i")
	accepted(t, "let m=[[1]]; m[if (true) { let i=0; i } else { 0 }, i]; i", nil)
	accepted(t, "let t=[[[1]]]; t[0, if (true) { let i=0; i } else { 0 }, i]", nil)
}
