package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) parseDestructure(opening token.Token, mutable bool) ast.Statement {
	pattern := p.parseDestructurePattern()
	if pattern == nil {
		return nil
	}
	node := &ast.DestructureStatement{Token: opening, Pattern: pattern, Mutable: mutable}
	if p.peekTokenIs(token.COLON) {
		p.nextToken()
		p.nextToken()
		node.Annotation = p.parseType()
		if node.Annotation == nil {
			return nil
		}
	}
	if !p.expectPeek(token.ASSIGN) {
		return nil
	}
	p.nextToken()
	node.Value = p.parseStatementValue()
	if node.Value == nil {
		return nil
	}
	return node
}

func (p *Parser) parseDestructurePattern() *ast.Pattern {
	pattern := p.parsePattern()
	if pattern == nil {
		return nil
	}
	if !destructureRoot(pattern) || !pattern.IsDestructure() {
		p.addError("let destructuring requires a tuple or struct of irrefutable patterns; use match for refutable patterns", pattern.Token)
		return nil
	}
	if !p.uniquePatternBinders(pattern) {
		return nil
	}
	return pattern
}

func destructureRoot(p *ast.Pattern)bool{return p.Kind==ast.TuplePattern||p.Kind==ast.StructPattern}
