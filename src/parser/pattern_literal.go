package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Patterns accept only literals, not expressions with evaluation effects.
func (p *Parser) parsePatternLiteral() ast.Expression {
	start := p.curToken.Span
	var literal ast.Expression
	switch p.curToken.Type {
	case token.TRUE, token.FALSE:
		literal = p.parseBoolean()
	case token.STRING:
		literal = p.parseStringLiteral()
	case token.LPAREN:
		literal = p.parseUnitPattern()
	default:
		literal = p.parseNumericPattern()
	}
	if literal != nil {
		p.locate(literal, start)
	}
	return literal
}

func (p *Parser) parseUnitPattern() ast.Expression {
	start := p.curToken
	if !p.expectPeek(token.RPAREN) {
		return nil
	}
	return &ast.UnitLiteral{Token: start}
}

func (p *Parser) parseNumericPattern() ast.Expression {
	switch p.curToken.Type {
	case token.INT:
		return p.parserIntegerLiteral()
	case token.FLOAT:
		return p.parseFloatLiteral()
	case token.MINUS:
		return p.parseNegativePattern()
	default:
		p.addError("expected a scalar literal or tagged pattern", p.curToken)
		return nil
	}
}

func (p *Parser) parseNegativePattern() ast.Expression {
	minus := p.curToken
	p.nextToken()
	var value ast.Expression
	switch p.curToken.Type {
	case token.INT:
		value = p.parserIntegerLiteral()
	case token.FLOAT:
		value = p.parseFloatLiteral()
	default:
		p.addError("negative pattern requires a numeric literal", p.curToken)
		return nil
	}
	if value == nil {
		return nil
	}
	p.locate(value, p.curToken.Span)
	return &ast.PrefixExpression{Token: minus, Operator: "-", Right: value}
}
