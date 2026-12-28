package parser

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// A nonempty list of type binders (optionally bounded) or const naturals.
func (p *Parser) parseGenericParameterNames() ([]*ast.TypeExpression, bool) {
	p.openAngle()
	names := make(map[string]bool)
	var params []*ast.TypeExpression
	for {
		start := p.peekToken.Span
		natural := p.peekTokenIs(token.CONST)
		if natural {
			p.nextToken()
		}
		if !p.expectPeek(token.IDENT) {
			return nil, false
		}
		name := p.curToken.Literal
		if names[name] {
			p.addError(fmt.Sprintf("duplicate type parameter %q", name), p.curToken)
			return nil, false
		}
		names[name] = true
		param := p.parseGenericParameter(natural)
		if param == nil {
			return nil, false
		}
		p.locate(param, start)
		params = append(params, param)
		if !p.moreListItems(token.GT) {
			break
		}
	}
	return params, p.closeAngle()
}

func (p *Parser) parseGenericParameter(natural bool) *ast.TypeExpression {
	param := &ast.TypeExpression{Token: p.curToken, Form: ast.NamedType}
	if natural {
		param.Form = ast.NaturalParameter
	} else if p.peekTokenIs(token.COLON) {
		p.nextToken()
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		param.Constraint = p.parseConstraintIntersection()
		if param.Constraint == nil {
			return nil
		}
	}
	return param
}
