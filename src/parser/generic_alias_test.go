package parser

import (
	"monkey-go/src/ast"
	"testing"
)

func TestGenericAliasSyntax(t *testing.T) {
	source:="alias Pair<A,B> = Tuple<A,B>;"
	program:=parseLocatedProgram(t,source)
	node:=program.Statements[0].(*ast.TypeAliasStatement)
	if len(node.TypeParameters)!=2 || node.String()!="alias Pair<A, B> = Tuple<A, B>;" {t.Fatal(node)}
	copy:=ast.Modify(node,func(n ast.Node)ast.Node{return n}).(*ast.TypeAliasStatement)
	if copy.TypeParameters[0]==node.TypeParameters[0] {t.Fatal("shared parameter syntax")}
	checkSpanText(t,node.Span(),source)
}
