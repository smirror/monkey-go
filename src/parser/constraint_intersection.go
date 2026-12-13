package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Only named generic bounds accept conjunction; this does not change
// expression operators, unions, dyn types, or the impl declaration grammar.
func(p *Parser) parseConstraintIntersection()*ast.TypeExpression{
	first:=p.parseConstraintName()
	if first==nil||!p.peekTokenIs(token.PLUS){return first}
	out:=&ast.TypeExpression{Token:first.Token,Form:ast.ConstraintIntersection,Arguments:[]*ast.TypeExpression{first}}
	for p.peekTokenIs(token.PLUS){
		p.nextToken()
		if !p.expectPeek(token.IDENT){return nil}
		part:=p.parseConstraintName();if part==nil{return nil}
		out.Arguments=append(out.Arguments,part)
	}
	p.locate(out,first.Span())
	return out
}
