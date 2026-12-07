package parser

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// A nonempty list of names with optional named interface bounds.
// Explicit type arguments at call sites keep the existing type grammar.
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
		start := p.curToken.Span
		if p.peekTokenIs(token.COLON) {
			p.nextToken()
			if !p.expectPeek(token.IDENT) { return nil,false }
			param.Constraint = &ast.TypeExpression{Token:p.curToken,Form:ast.NamedType}
			p.locate(param.Constraint,p.curToken.Span)
		}
		p.locate(param,start)
		params = append(params, param)
		if !p.peekTokenIs(token.COMMA) {
			break
		}
		p.nextToken()
	}
	return params, p.expectPeek(token.RBRACKET)
}
