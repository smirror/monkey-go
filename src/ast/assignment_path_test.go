package ast_test

import (
	"monkey-go/src/ast"
	"testing"
)

func TestAssignmentPathOrder(t *testing.T){
	program:=parseModifyProgram(t,"a[1][2] = 42")
	node:=program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
	path:=ast.AssignmentPathOf(node.Left)
	if path.Root.Value!="a"{t.Fatal("wrong root")}
	if len(path.Indices)!=2{t.Fatal("missing index")}
	if path.Indices[0].Index.String()!="1"{t.Fatal("outer index first")}
	if path.Indices[1].Index.String()!="2"{t.Fatal("inner index last")}
}

func TestAssignmentPathInvalidRootAndMacro(t *testing.T){
	for _,expr:=range []ast.Expression{
		nil,&ast.IndexExpression{}, &ast.MacroExpansion{},
		&ast.MacroExpansion{Body:&ast.BlockStatement{Statements:[]ast.Statement{&ast.ReturnStatement{}}}},
		&ast.IndexExpression{Left:&ast.ArrayLiteral{},Index:&ast.IntegerLiteral{}},
	}{
		if path:=ast.AssignmentPathOf(expr);path.Root!=nil{t.Fatal("invalid path accepted")}
	}
	name:=&ast.Identifier{Value:"a"}
	expansion:=&ast.MacroExpansion{Body:&ast.BlockStatement{Statements:[]ast.Statement{
		&ast.ExpressionStatement{Expression:&ast.IndexExpression{Left:name,Index:&ast.IntegerLiteral{Value:1}}},
	}}}
	path:=ast.AssignmentPathOf(expansion)
	if path.Root!=name{t.Fatal("macro root lost")}
	if len(path.Indices)!=1{t.Fatal("macro path lost")}
}
