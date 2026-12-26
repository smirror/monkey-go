package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// A slice has a single half-open range. The colon is not an expression
// operator, and cannot be mistaken for a generic type argument.
func (p *Parser) parseSlice(left ast.Expression, bracket token.Token, start ast.Expression) ast.Expression {
	if _, indexed := left.(*ast.IndexExpression); indexed {
		p.addError("cannot slice an indexed value directly; check for absence before slicing", bracket)
	}
	p.nextToken() // colon
	node := &ast.SliceExpression{Token: bracket, Left: left, Start: start}
	if !p.peekTokenIs(token.RBRACKET) {
		p.nextToken()
		node.Stop = p.parseExpression(LOWEST)
		if node.Stop == nil {
			return nil
		}
	}
	if !p.expectPeek(token.RBRACKET) {
		return nil
	}
	return node
}
