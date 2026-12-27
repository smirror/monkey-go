package parser

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// A nonempty list of names with optional named interface bounds.
// Explicit type arguments at call sites keep the existing type grammar.
func (p *Parser) parseGenericParameterNames() ([]*ast.TypeExpression, bool) {
	p.openAngle()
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
		param := p.parseGenericParameter()
		if param == nil {
			return nil, false
		}
		params = append(params, param)
		if !p.moreListItems(token.GT) {
			break
		}
	}
	return params, p.closeAngle()
}

func (p *Parser) parseGenericParameter() *ast.TypeExpression {
	param := &ast.TypeExpression{Token: p.curToken, Form: ast.NamedType}
	if p.peekTokenIs(token.COLON) {
		p.nextToken()
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		param.Constraint = p.parseConstraintIntersection()
		if param.Constraint == nil {
			return nil
		}
	}
	p.locate(param, param.Token.Span)
	return param
}
