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
	var ok bool
	node.Stop, ok = p.sliceStop()
	if !ok {
		return nil
	}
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

func (p *Parser) sliceStop() (ast.Expression, bool) {
	var stop ast.Expression
	switch p.peekToken.Type {
	case token.RBRACKET, token.COMMA, token.COLON:
		// Omitted upper bound.
	default:
		p.nextToken()
		stop = p.parseExpression(LOWEST)
		if stop == nil {
			return nil, false
		}
	}
	if p.peekTokenIs(token.COLON) {
		p.addError("slice steps are not supported; use range(start, stop, step) to iterate indices", p.peekToken)
		return nil, false
	}
	return stop, true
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
	stop, ok := p.sliceStop()
	if !ok {
		return nil
	}
	return &ast.SliceRange{Start: start, Stop: stop}
}
