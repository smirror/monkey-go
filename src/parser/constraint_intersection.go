package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// The conjunction is shared by generic bounds and parenthesized dynamic
// contracts. Neither impl headers nor ordinary type expressions admit '+'.
func (p *Parser) parseConstraintIntersection() *ast.TypeExpression {
	first := p.parseConstraintName()
	if first == nil || !p.peekTokenIs(token.PLUS) {
		return first
	}
	out := &ast.TypeExpression{Token: first.Token, Form: ast.ConstraintIntersection, Arguments: []*ast.TypeExpression{first}}
	for p.peekTokenIs(token.PLUS) {
		p.nextToken()
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		part := p.parseConstraintName()
		if part == nil {
			return nil
		}
		out.Arguments = append(out.Arguments, part)
	}
	p.locate(out, first.Span())
	return out
}

func (p *Parser) dynamicTypeStart() bool {
	if p.curToken.Literal != "dyn" {
		return false
	}
	return p.peekTokenIs(token.IDENT) || p.peekTokenIs(token.LPAREN)
}

func (p *Parser) parseDynamicType() *ast.TypeExpression {
	node := &ast.TypeExpression{Token: p.curToken, Form: ast.DynamicType}
	p.nextToken()
	if p.curTokenIs(token.IDENT) {
		node.Constraint = p.parseConstraintName()
	} else {
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		node.Constraint = p.parseConstraintIntersection()
		if !p.expectPeek(token.RPAREN) {
			return nil
		}
	}
	if node.Constraint == nil {
		return nil
	}
	return node
}
