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
	params, ok := p.parseOptionalGenericParameters(token.FUNCTION)
	if !ok {
		return nil
	}
	node.TypeParameters = params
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
// is used for variant declarations and patterns. Construction uses the
// ordinary field/call grammar.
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
	typ := p.parseMemberTypeAtom()
	if typ == nil || !p.expectPeek(token.DOT) {
		return nil, token.Token{}, false
	}
	if !p.expectPeek(token.IDENT) {
		return nil, token.Token{}, false
	}
	return typ, p.curToken, true
}

func (p *Parser) parseEnumPattern(pattern *ast.Pattern) bool {
	typ, variant, ok := p.enumQualifier()
	if !ok {
		return false
	}
	if typ.Qualifier.Literal == "" {
		if kind, known := ast.TagPatternKind(typ.Token.Literal, variant.Literal); known {
			return p.parseQualifiedTagPattern(pattern, typ, variant, kind)
		}
		// Consume the payload as an ordinary enum pattern after a bad tag.
		// Otherwise its closing parenthesis and the next arm cause more errors.
		switch typ.Token.Literal {
		case "Option":
			p.addError("unknown Option pattern tag; use 'Option.Some' or 'Option.None'", variant)
		case "Result":
			p.addError("unknown Result pattern tag; use 'Result.Ok' or 'Result.Err'", variant)
		}
	}
	return p.parseVariantPattern(pattern, typ, variant)
}

func (p *Parser) parseVariantPattern(pattern *ast.Pattern, typ *ast.TypeExpression, variant token.Token) bool {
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

func (p *Parser) parseQualifiedTagPattern(pattern *ast.Pattern, typ *ast.TypeExpression, variant token.Token, kind ast.PatternKind) bool {
	if len(typ.Arguments) != 0 {
		tag := typ.Token.Literal + "." + variant.Literal
		p.addError("use '"+tag+"' without type arguments in a pattern", variant)
	}
	pattern.Token = variant
	pattern.Kind = kind
	pattern.EnumType = typ // retain the qualified source spelling for display/copy
	if kind == ast.NonePattern {
		if p.peekTokenIs(token.LPAREN) {
			p.nextToken()
			return p.expectPeek(token.RPAREN)
		}
		return true
	}
	if !p.expectPeek(token.LPAREN) {
		return false
	}
	p.nextToken()
	pattern.Payload = p.parsePattern()
	return pattern.Payload != nil && p.expectPeek(token.RPAREN)
}
