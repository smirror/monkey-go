package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestPropagationCopyAndRendering(t *testing.T){
	p:=parseModifyProgram(t,"x?")
	n:=p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.PropagateExpression)
	if n.String()!="(x?)"{t.Fatal(n.String())}
	if n.TokenLiteral()!="?"{t.Fatal("missing token")}
	copied:=ast.Modify(p,func(node ast.Node)ast.Node{return node}).(*ast.Program)
	m:=copied.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.PropagateExpression)
	if m.Operand==n.Operand{t.Fatal("shared operand")}
}
