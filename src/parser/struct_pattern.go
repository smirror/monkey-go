package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// A type qualifier followed by a brace is a named product pattern.
// Enum qualification and ordinary binders keep their existing grammar.
func (p *Parser) structPatternStart() bool {
	if !p.curTokenIs(token.IDENT) {
		return false
	}
	if p.peekTokenIs(token.LBRACE) {
		return true
	}
	if !p.peekTokenIs(token.LT) && !p.peekTokenIs(token.DOT) {
		return false
	}
	checkpoint := p.checkpoint()
	typ := p.parseTypePrimaryQualified(true)
	ok := typ != nil && p.peekTokenIs(token.LBRACE)
	p.restore(checkpoint)
	return ok
}

func (p *Parser) parseStructPattern(pattern *ast.Pattern) bool {
	typ := p.parseTypePrimaryQualified(true)
	if typ == nil || !p.expectPeek(token.LBRACE) {
		return false
	}
	pattern.Kind = ast.StructPattern
	pattern.StructType = typ
	for !p.peekTokenIs(token.RBRACE) {
		if !p.expectPeek(token.IDENT) {
			return false
		}
		name := p.curToken
		child := p.structFieldPattern(name)
		if child == nil {
			return false
		}
		pattern.FieldNames = append(pattern.FieldNames, name)
		pattern.Elements = append(pattern.Elements, child)
		if p.peekTokenIs(token.RBRACE) {
			break
		}
		if !p.expectPeek(token.COMMA) {
			return false
		}
	}
	return p.expectPeek(token.RBRACE)
}
func (p *Parser) structFieldPattern(name token.Token) *ast.Pattern {
	if p.peekTokenIs(token.COLON) {
		p.nextToken()
		p.nextToken()
		return p.parsePattern()
	}
	out := &ast.Pattern{Token: name, Kind: ast.BindingPattern, Name: identifier(name)}
	p.locate(out, name.Span)
	return out
}
