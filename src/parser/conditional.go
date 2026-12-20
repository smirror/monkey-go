package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) parseConditionalHeader() (*ast.Pattern, ast.Expression) {
	p.nextToken()
	if !p.curTokenIs(token.LET) {
		return nil, p.parseBlockHeader()
	}
	p.nextToken()
	pattern := p.parsePattern()
	if pattern == nil || !p.uniquePatternBinders(pattern) {
		return nil, nil
	}
	if pattern.Kind == ast.BindingPattern && pattern.Token.Literal == "none" {
		p.addError("'none' binds a value. Use 'None' to match absence in a conditional let", pattern.Token)
	} else if pattern.Kind == ast.BindingPattern || pattern.Kind == ast.WildcardPattern {
		p.addError("conditional let requires a pattern that can fail", pattern.Token)
		return nil, nil
	}
	if !p.expectPeek(token.ASSIGN) {
		return nil, nil
	}
	p.nextToken()
	return pattern, p.parseBlockHeader()
}

// Lower before expansion so macros and both engines see the same arm scopes.
func conditionalMatch(node *ast.IfExpression, pattern *ast.Pattern, end token.Token) *ast.MatchExpression {
	fallback := &ast.Pattern{Kind: ast.WildcardPattern, Token: token.Token{Type: token.IDENT, Literal: "_", Span: pattern.Span()}}
	ast.SetSpan(fallback, pattern.Span())
	if node.Alternative == nil {
		// As for ordinary if, discard the successful branch's value without else.
		unit := &ast.UnitLiteral{Token: end}
		ast.SetSpan(unit, end.Span)
		tail := &ast.ExpressionStatement{Token: end, Expression: unit}
		ast.SetSpan(tail, end.Span)
		node.Consequence.Statements = append(node.Consequence.Statements, tail)
		node.Alternative = &ast.BlockStatement{Token: end}
		ast.SetSpan(node.Alternative, end.Span)
	}
	return &ast.MatchExpression{Token: node.Token, Subject: node.Condition, Arms: []ast.MatchArm{
		{Pattern: pattern, Body: node.Consequence},
		{Pattern: fallback, Body: node.Alternative},
	}}
}
