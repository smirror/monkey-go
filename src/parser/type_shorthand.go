package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Normalize sugar immediately to the same NamedType constructor tree.
// Preserve the opening token's source span and the original node spans;
// String() and the checker see the ordinary constructor name.
func shorthandType(open token.Token, name string, args ...*ast.TypeExpression) *ast.TypeExpression {
	open.Type, open.Literal = token.IDENT, name
	return &ast.TypeExpression{Token: open, Form: ast.NamedType, Arguments: args, Shorthand: true}
}

func (p *Parser) parseSequenceType() *ast.TypeExpression {
	open := p.curToken
	p.nextToken()
	element := p.parseType()
	if element == nil {
		return nil
	}
	name := "Array"
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
		name = "Matrix"
	}
	if !p.expectPeek(token.RBRACKET) {
		return nil
	}
	return shorthandType(open, name, element)
}

func (p *Parser) parseHashMapType() *ast.TypeExpression {
	open := p.curToken
	p.nextToken()
	key := p.parseType()
	if key == nil || !p.expectPeek(token.COLON) {
		return nil
	}
	p.nextToken()
	value := p.parseType()
	if value == nil || !p.expectPeek(token.RBRACE) {
		return nil
	}
	return shorthandType(open, "HashMap", key, value)
}
