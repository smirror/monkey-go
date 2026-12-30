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
	if !ok {
		return ast.MatchArm{}, false
	}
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
	if p.structPatternStart() {
		return p.parseStructPattern(pattern)
	}
	if p.peekTokenIs(token.DOT) || p.peekTokenIs(token.LT) {
		return p.parseEnumPattern(pattern)
	}
	name := p.patternTag()
	switch name {
	case "_":
		pattern.Kind = ast.WildcardPattern
	case "None":
		pattern.Kind = ast.NonePattern
		if p.peekTokenIs(token.LPAREN) {
			p.addError("use 'None' without parentheses in a pattern", p.curToken)
			p.nextToken()
			return p.expectPeek(token.RPAREN)
		}
	case "Some", "Ok", "Err":
		return p.parseTaggedPattern(pattern, name)
	default:
		pattern.Kind = ast.BindingPattern
		pattern.Name = identifier(p.curToken)
	}
	return true
}

// Recover with the corresponding tag so the rest of the arm still parses.
func (p *Parser) patternTag() string {
	name := p.curToken.Literal
	if !p.peekTokenIs(token.LPAREN) {
		return name
	}
	if name == "none" {
		return "None"
	}
	tag := map[string]string{"some": "Some", "ok": "Ok", "err": "Err"}[name]
	if tag == "" {
		return name
	}
	p.addError("use '"+tag+"' instead of '"+name+"' in a pattern", p.curToken)
	return tag
}

func (p *Parser) parseTaggedPattern(pattern *ast.Pattern, name string) bool {
	pattern.Kind = map[string]ast.PatternKind{
		"Some": ast.SomePattern, "Ok": ast.OkPattern, "Err": ast.ErrPattern,
	}[name]
	if !p.expectPeek(token.LPAREN) {
		return false
	}
	p.nextToken()
	pattern.Payload = p.parsePattern()
	return pattern.Payload != nil && p.expectPeek(token.RPAREN)
}
