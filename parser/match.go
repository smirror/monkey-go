package parser

import (
	"monkey-go/ast"
	"monkey-go/token"
)

func (p *Parser) parseMatchExpression() ast.Expression {
	node := &ast.MatchExpression{Token: p.curToken}
	p.nextToken()
	node.Subject = p.parseExpression(LOWEST)
	if node.Subject == nil || !p.expectPeek(token.LBRACE) {
		return nil
	}
	if p.peekTokenIs(token.RBRACE) {
		p.addError("match requires at least one arm", p.peekToken)
		return nil
	}
	for {
		p.nextToken()
		pattern := p.parsePattern()
		if pattern == nil || !p.expectPeek(token.FAT_ARROW) {
			return nil
		}
		body := p.parseMatchArmBody()
		if body == nil {
			return nil
		}
		node.Arms = append(node.Arms, ast.MatchArm{Pattern: pattern, Body: body})
		if p.peekTokenIs(token.RBRACE) {
			break
		}
		if !p.expectPeek(token.COMMA) {
			return nil
		}
		if p.peekTokenIs(token.RBRACE) {
			break
		}
	}
	if !p.expectPeek(token.RBRACE) {
		return nil
	}
	return node
}

func (p *Parser) parseMatchArmBody() *ast.BlockStatement {
	p.nextToken()
	if p.curTokenIs(token.LBRACE) {
		return p.parseBlockStatement()
	}
	start := p.curToken.Span
	value := p.parseExpression(LOWEST)
	if value == nil {
		return nil
	}
	stmt := &ast.ExpressionStatement{Token: token.Token{Span: start}, Expression: value}
	p.locate(stmt, start)
	body := &ast.BlockStatement{Token: token.Token{Span: start}, Statements: []ast.Statement{stmt}}
	p.locate(body, start)
	return body
}

func (p *Parser) parsePattern() *ast.Pattern {
	start := p.curToken.Span
	pattern := &ast.Pattern{Token: p.curToken}
	if p.curTokenIs(token.IDENT) {
		if !p.parseNamedPattern(pattern) {
			return nil
		}
	} else {
		pattern.Kind = ast.LiteralPattern
		pattern.Literal = p.parsePatternLiteral()
		if pattern.Literal == nil {
			return nil
		}
	}
	p.locate(pattern, start)
	return pattern
}

func (p *Parser) parseNamedPattern(pattern *ast.Pattern) bool {
	switch p.curToken.Literal {
	case "_":
		pattern.Kind = ast.WildcardPattern
	case "None":
		pattern.Kind = ast.NonePattern
	case "Some", "Ok", "Err":
		return p.parseTaggedPattern(pattern)
	default:
		pattern.Kind = ast.BindingPattern
		pattern.Name = identifier(p.curToken)
	}
	return true
}

func (p *Parser) parseTaggedPattern(pattern *ast.Pattern) bool {
	pattern.Kind = map[string]ast.PatternKind{
		"Some": ast.SomePattern, "Ok": ast.OkPattern, "Err": ast.ErrPattern,
	}[pattern.Token.Literal]
	if !p.expectPeek(token.LPAREN) {
		return false
	}
	p.nextToken()
	pattern.Payload = p.parsePattern()
	return pattern.Payload != nil && p.expectPeek(token.RPAREN)
}

func (p *Parser) parsePatternLiteral() ast.Expression {
	start := p.curToken.Span
	var literal ast.Expression
	switch p.curToken.Type {
	case token.INT:
		literal = p.parserIntegerLiteral()
	case token.FLOAT:
		literal = p.parseFloatLiteral()
	case token.STRING:
		literal = p.parseStringLiteral()
	case token.TRUE, token.FALSE:
		literal = p.parseBoolean()
	case token.LPAREN:
		if !p.expectPeek(token.RPAREN) {
			return nil
		}
		literal = &ast.UnitLiteral{Token: p.curToken}
	case token.MINUS:
		literal = p.parseNegativePatternLiteral()
	default:
		p.addError("expected a literal, binding, wildcard or tagged pattern", p.curToken)
		return nil
	}
	if literal != nil {
		p.locate(literal, start)
	}
	return literal
}

func (p *Parser) parseNegativePatternLiteral() ast.Expression {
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
