package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// A comma distinguishes a nonempty tuple from ordinary grouping.
// A final comma is permitted; () remains Unit.
func (p *Parser) parseTupleLiteral(opening token.Token, first ast.Expression) ast.Expression {
	node := &ast.TupleLiteral{Token: opening, Elements: []ast.Expression{first}}
	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		if p.peekTokenIs(token.RPAREN) {
			break
		}
		p.nextToken()
		element := p.parseExpression(LOWEST)
		if element == nil {
			return nil
		}
		node.Elements = append(node.Elements, element)
	}
	if !p.expectPeek(token.RPAREN) {
		return nil
	}
	return node
}
