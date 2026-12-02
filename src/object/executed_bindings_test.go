package object

import (
	"monkey-go/src/ast"
	"testing"
)

func TestExecutedRootBindingsFollowActualCells(t *testing.T) {
	root := NewEnvironment()
	x := ast.Symbol{Name: "x"}
	root.DeclareResolvedSymbol(x, &Integer{Value: 1}, true, 12)
	old := root.Capture()
	root.Reassign("x", &Integer{Value: 2})
	if root.ExecutedRootBindings()[x] != 12 {
		t.Fatal("assignment changed declaration identity")
	}
	root.DeclareResolvedSymbol(x, &String{Value: "new"}, false, 13)
	if root.ExecutedRootBindings()[x] != 13 {
		t.Fatal("shadowing lost new identity")
	}
	if old.ExecutedRootBindings()[x] != 12 {
		t.Fatal("capture lost original declaration identity")
	}
	child := NewEnclosedEnvironment(root)
	y := ast.Symbol{Name: "local"}
	child.DeclareResolvedSymbol(y, &Integer{Value: 1}, false, 14)
	if _, ok := child.ExecutedRootBindings()[y]; ok {
		t.Fatal("local escaped into root snapshot")
	}
	root.Set("host", &Integer{Value: 1})
	if root.ExecutedRootBindings()[ast.Symbol{Name: "host"}] != 0 {
		t.Fatal("dynamic host binding has a checked identity")
	}
}
