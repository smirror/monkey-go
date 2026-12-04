package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/lexer"
	"testing"
)

func TestPostfixPropagationPrecedence(t *testing.T){
	p:=parseLocatedProgram(t,"get(xs,i)? + 1")
	infix:=p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
	propagation:=infix.Left.(*ast.PropagateExpression)
	if _,ok:=propagation.Operand.(*ast.CallExpression);!ok{t.Fatal("call was not operand")}
	checkSpanText(t,propagation.Span(),"get(xs,i)?")
	if propagation.TokenLiteral()!="?"{t.Fatal("missing question token")}
}

func TestNestedPostfixPropagation(t *testing.T){
	p:=parseLocatedProgram(t,"x??")
	outer:=p.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.PropagateExpression)
	if _,ok:=outer.Operand.(*ast.PropagateExpression);!ok{t.Fatal("nested postfix lost")}
	for _,source:=range []string{"?x","?","x + ?"}{
		parser:=New(lexer.New(source))
		parser.ParseProgram()
		if len(parser.Diagnostics())==0{t.Fatal("accepted prefix question")}
	}
}
