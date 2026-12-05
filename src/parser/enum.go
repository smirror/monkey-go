package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) enumDeclarationStart() bool {
	return p.curTokenIs(token.IDENT) && p.curToken.Literal == "enum" && p.peekTokenIs(token.IDENT)
}

func (p *Parser) parseEnumDeclaration() ast.Statement {
	node := &ast.EnumStatement{Token: p.curToken}
	p.nextToken()
	node.Name = p.curToken
	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	if p.peekTokenIs(token.RBRACE) {
		p.addError("enum requires at least one variant", p.peekToken)
		return nil
	}
	for {
		variant, ok := p.parseEnumVariant()
		if !ok {
			return nil
		}
		node.Variants = append(node.Variants, variant)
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
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return node
}

func (p *Parser) parseEnumVariant() (ast.EnumVariant, bool) {
	if !p.expectPeek(token.IDENT) {
		return ast.EnumVariant{}, false
	}
	variant := ast.EnumVariant{Name: p.curToken}
	ok := p.parseEnumPayload(func() bool {
		typ := p.parseType()
		if typ == nil {
			return false
		}
		variant.Payload = append(variant.Payload, typ)
		return true
	})
	return variant, ok
}

// Nullary variants may omit parentheses. The same payload-list grammar
// is used for variant declarations, constructions and patterns.
func (p *Parser) parseEnumPayload(read func() bool) bool {
	if !p.peekTokenIs(token.LPAREN) {
		return true
	}
	p.nextToken()
	for !p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		if !read() {
			return false
		}
		if p.peekTokenIs(token.RPAREN) {
			break
		}
		if !p.expectPeek(token.COMMA) {
			return false
		}
	}
	return p.expectPeek(token.RPAREN)
}

func (p *Parser) enumQualifier() (*ast.TypeExpression, token.Token, bool) {
	typ := &ast.TypeExpression{Token: p.curToken, Form: ast.NamedType}
	p.locate(typ, p.curToken.Span)
	p.nextToken() // ::
	if !p.expectPeek(token.IDENT) {
		return nil, token.Token{}, false
	}
	return typ, p.curToken, true
}

func (p *Parser) parseEnumLiteral() ast.Expression {
	scope := p.peekToken
	typ, variant, ok := p.enumQualifier()
	if !ok {
		return nil
	}
	node := &ast.EnumLiteral{Token: scope, Type: typ, Variant: variant}
	if !p.parseEnumPayload(func() bool {
		value := p.parseExpression(LOWEST)
		if value == nil {
			return false
		}
		node.Elements = append(node.Elements, value)
		return true
	}) {
		return nil
	}
	return node
}

func (p *Parser) parseEnumPattern(pattern *ast.Pattern) bool {
	typ, variant, ok := p.enumQualifier()
	if !ok {
		return false
	}
	pattern.Kind = ast.EnumPattern
	pattern.EnumType = typ
	pattern.Variant = variant
	return p.parseEnumPayload(func() bool {
		element := p.parsePattern()
		if element == nil {
			return false
		}
		pattern.Elements = append(pattern.Elements, element)
		return true
	})
}
