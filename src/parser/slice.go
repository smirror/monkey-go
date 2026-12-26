package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Each axis uses a half-open range. A second range is distinguished from
// a missing stop by the comma; a bare coordinate is not a range.
func (p *Parser) parseSlice(left ast.Expression, bracket token.Token, start ast.Expression) ast.Expression {
	p.nextToken() // colon
	node := &ast.SliceExpression{Token: bracket, Left: left, Start: start}
	node.Stop = p.sliceStop()
	if p.peekTokenIs(token.COMMA) {
		p.nextToken()
		node.Columns = p.columnRange()
		if node.Columns == nil {
			return nil
		}
	}
	if !p.expectPeek(token.RBRACKET) {
		return nil
	}
	return node
}

func (p *Parser) sliceStop() ast.Expression {
	if p.peekTokenIs(token.RBRACKET) || p.peekTokenIs(token.COMMA) {
		return nil
	}
	p.nextToken()
	return p.parseExpression(LOWEST)
}

func (p *Parser) columnRange() *ast.SliceRange {
	var start ast.Expression
	if !p.peekTokenIs(token.COLON) {
		p.nextToken()
		start = p.parseExpression(LOWEST)
		if start == nil {
			return nil
		}
	}
	if !p.expectPeek(token.COLON) {
		return nil
	}
	return &ast.SliceRange{Start: start, Stop: p.sliceStop()}
}
