package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) parseMatchExpression() ast.Expression {
	node := &ast.MatchExpression{Token: p.curToken}
	p.nextToken()
	node.Subject = p.parseBlockHeader()
	if node.Subject == nil || !p.expectPeek(token.LBRACE) {
		return nil
	}
	arms, ok := p.parseMatchArms()
	if !ok {
		return nil
	}
	node.Arms = arms
	return node
}

func (p *Parser) parseMatchArms() ([]ast.MatchArm, bool) {
	if p.peekTokenIs(token.RBRACE) {
		p.addError("match requires at least one arm", p.peekToken)
		return nil, false
	}
	var arms []ast.MatchArm
	for {
		arm, ok := p.parseMatchArm()
		if !ok {
			return nil, false
		}
		arms = append(arms, arm)
		if p.peekTokenIs(token.RBRACE) {
			break
		}
		// Only a directly braced arm owns its closing brace. An
		// expression such as a record or an if can also end in "}".
		if arm.Body.Token.Type == token.LBRACE && !p.peekTokenIs(token.COMMA) {
			continue
		}
		if !p.expectPeek(token.COMMA) {
			return nil, false
		}
		if p.peekTokenIs(token.RBRACE) {
			break
		}
	}
	return arms, p.expectPeek(token.RBRACE)
}

func (p *Parser) parseMatchArm() (ast.MatchArm, bool) {
	p.nextToken()
	pattern := p.parsePattern()
	if pattern == nil || !p.uniquePatternBinders(pattern) {
		return ast.MatchArm{}, false
	}
	guard, ok := p.parseMatchGuard()
	if !ok { return ast.MatchArm{}, false }
	if !p.expectPeek(token.FAT_ARROW) {
		return ast.MatchArm{}, false
	}
	body := p.parseMatchArmBody()
	return ast.MatchArm{Pattern: pattern, Guard: guard, Body: body}, body != nil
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
	return p.expressionBlock(start, value)
}

func (p *Parser) expressionBlock(start token.Span, value ast.Expression) *ast.BlockStatement {
	stmt := &ast.ExpressionStatement{Token: token.Token{Span: start}, Expression: value}
	p.locate(stmt, start)
	body := &ast.BlockStatement{Token: token.Token{Span: start}, Statements: []ast.Statement{stmt}}
	p.locate(body, start)
	return body
}

func (p *Parser) parsePattern() *ast.Pattern {
	start := p.curToken.Span
	pattern := &ast.Pattern{Token: p.curToken}
	if !p.parsePatternAtom(pattern) {
		return nil
	}
	p.locate(pattern, start)
	return pattern
}

func (p *Parser) parsePatternAtom(pattern *ast.Pattern) bool {
	if p.curTokenIs(token.IDENT) {
		return p.parseNamedPattern(pattern)
	}
	if p.curTokenIs(token.LPAREN) && !p.peekTokenIs(token.RPAREN) {
		return p.parseTuplePattern(pattern)
	}
	pattern.Kind = ast.LiteralPattern
	pattern.Literal = p.parsePatternLiteral()
	return pattern.Literal != nil
}

func (p *Parser) parseNamedPattern(pattern *ast.Pattern) bool {
	if p.structPatternStart(){return p.parseStructPattern(pattern)}
	if p.peekTokenIs(token.DOT) || p.peekTokenIs(token.LBRACKET) {
		return p.parseEnumPattern(pattern)
	}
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
	return p.parseTagPayload(pattern)
}

func (p *Parser) parseTagPayload(pattern *ast.Pattern) bool {
	if !p.expectPeek(token.LPAREN) {
		return false
	}
	p.nextToken()
	pattern.Payload = p.parsePattern()
	if pattern.Payload == nil {
		return false
	}
	if p.peekTokenIs(token.COMMA) {
		p.nextToken()
	}
	return p.expectPeek(token.RPAREN)
}
