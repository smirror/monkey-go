package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) parseMatchGuard() (ast.Expression, bool) {
	if !p.peekTokenIs(token.IF) {
		return nil, true
	}
	p.nextToken()
	p.nextToken()
	guard := p.parseExpression(LOWEST)
	return guard, guard != nil
}
