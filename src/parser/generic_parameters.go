package parser

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Only a nonempty list of names is accepted here. Type constraints and
// explicit type arguments at call sites have independent grammar decisions.
func (p *Parser) parseGenericParameterNames() ([]*ast.TypeExpression, bool) {
	p.nextToken() // [
	names := make(map[string]bool)
	var params []*ast.TypeExpression
	for {
		if !p.expectPeek(token.IDENT) {
			return nil, false
		}
		name := p.curToken.Literal
		if names[name] {
			p.addError(fmt.Sprintf("duplicate type parameter %q", name), p.curToken)
			return nil, false
		}
		names[name] = true
		param := &ast.TypeExpression{Token: p.curToken, Form: ast.NamedType}
		p.locate(param, p.curToken.Span)
		params = append(params, param)
		if !p.peekTokenIs(token.COMMA) {
			break
		}
		p.nextToken()
	}
	return params, p.expectPeek(token.RBRACKET)
}
