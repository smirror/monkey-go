package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Lower to ordinary calls and string addition before macro expansion.
// Keep even the empty prefix: a custom format method must return String.
func (p *Parser) parseInterpolatedString() ast.Expression {
	restore := p.allowRecordLiteral()
	defer restore()
	var result ast.Expression = interpolationText(p.curToken)
	for {
		field := p.parseInterpolationField()
		if field == nil {
			return nil
		}
		result = p.joinInterpolation(result, field)
		p.nextToken()
		if p.curToken.Literal != "" {
			result = p.joinInterpolation(result, interpolationText(p.curToken))
		}
		if p.curTokenIs(token.INTERP_END) {
			return result
		}
	}
}

func (p *Parser) parseInterpolationField() ast.Expression {
	p.nextToken()
	switch p.curToken.Type {
	case token.INTERP_MIDDLE, token.INTERP_END, token.FORMAT_SPEC, token.EOF:
		p.addError("expected expression in interpolation", p.curToken)
		return nil
	}
	expr := p.parseExpression(LOWEST)
	if expr == nil {
		return nil
	}
	span := expr.Span()
	member := &ast.FieldExpression{
		Left:  expr,
		Token: token.Token{Type: token.DOT, Literal: ".", Span: span},
		Name:  token.Token{Type: token.IDENT, Literal: "format", Span: span},
	}
	ast.SetSpan(member, span)
	spec := token.Token{Span: span}
	if p.peekTokenIs(token.FORMAT_SPEC) {
		p.nextToken()
		spec = p.curToken
	}
	if p.peekTokenIs(token.ILLEGAL) {
		return nil
	}
	if !p.peekTokenIs(token.INTERP_MIDDLE) && !p.peekTokenIs(token.INTERP_END) {
		p.addError("expected } after interpolation expression", p.peekToken)
		return nil
	}
	call := &ast.CallExpression{
		Token:     token.Token{Type: token.LPAREN, Literal: "(", Span: span},
		Function:  member,
		Arguments: []ast.Expression{interpolationText(spec)},
	}
	p.locate(call, span)
	return call
}

func interpolationText(tok token.Token) *ast.StringLiteral {
	tok.Type = token.STRING
	text := &ast.StringLiteral{Token: tok, Value: tok.Literal}
	ast.SetSpan(text, tok.Span)
	return text
}

func (p *Parser) joinInterpolation(left, right ast.Expression) ast.Expression {
	sum := &ast.InfixExpression{
		Token: token.Token{Type: token.PLUS, Literal: "+", Span: right.Span()},
		Left:  left, Operator: "+", Right: right,
	}
	p.locate(sum, left.Span())
	return sum
}
