package parser

import (
	"monkey-go/ast"
	"monkey-go/token"
)

// Type grammar (only after a declaration colon or a function result arrow):
// type = atom { "|" atom }
// atom = name [ "<" type { "," type } ">" ]
//      | "(" [ type ] ")" | "fn" "(" [ parameter { "," parameter } ] ")" "->" type
// parameter = [ "lazy" ] type
// A callable result consumes a full type, so group a callable to union it.
func (p *Parser) parseBindingType(binder *ast.Identifier) bool {
	p.nextToken() // colon
	p.nextToken()
	binder.Annotation = p.parseType()
	return binder.Annotation != nil
}

func (p *Parser) parseType() *ast.TypeExpression {
	start := p.curToken.Span
	first := p.parseTypeAtom()
	if first == nil || !p.peekTokenIs(token.PIPE) {
		return first
	}
	union := &ast.TypeExpression{Token: p.peekToken, Form: ast.UnionType, Arguments: []*ast.TypeExpression{first}}
	for p.peekTokenIs(token.PIPE) {
		p.nextToken()
		p.nextToken()
		member := p.parseTypeAtom()
		if member == nil {
			return nil
		}
		union.Arguments = append(union.Arguments, member)
	}
	p.locate(union, start)
	return union
}

func (p *Parser) parseTypeAtom() *ast.TypeExpression {
	start := p.curToken.Span
	var result *ast.TypeExpression
	switch p.curToken.Type {
	case token.IDENT:
		result = p.parseNamedType()
	case token.LPAREN:
		result = p.parseGroupedType()
	case token.FUNCTION:
		result = p.parseFunctionType()
	default:
		p.addError("expected type expression", p.curToken)
		return nil
	}
	if result != nil {
		p.locate(result, start)
	}
	return result
}

func (p *Parser) parseNamedType() *ast.TypeExpression {
	named := &ast.TypeExpression{Token: p.curToken, Form: ast.NamedType}
	if !p.peekTokenIs(token.LT) {
		return named
	}
	p.nextToken()
	for {
		p.nextToken()
		arg := p.parseType()
		if arg == nil {
			return nil
		}
		named.Arguments = append(named.Arguments, arg)
		if !p.peekTokenIs(token.COMMA) {
			break
		}
		p.nextToken()
	}
	if !p.closeTypeArguments() {
		return nil
	}
	return named
}

// In a type context, >= at the closing delimiter may be the generic's
// closing > immediately followed by the initializer's =. Preserve both spans
// without changing the lexer's longest-match rule for ordinary expressions.
func (p *Parser) closeTypeArguments() bool {
	if !p.peekTokenIs(token.GTE) {
		return p.expectPeek(token.GT)
	}
	tok := p.peekToken
	mid := tok.Span.Start
	mid.Offset++
	mid.Column++
	p.curToken = token.Token{Type: token.GT, Literal: ">", Span: token.Span{Source: tok.Span.Source, Start: tok.Span.Start, End: mid}}
	p.peekToken = token.Token{Type: token.ASSIGN, Literal: "=", Span: token.Span{Source: tok.Span.Source, Start: mid, End: tok.Span.End}}
	return true
}

func (p *Parser) parseGroupedType() *ast.TypeExpression {
	group := &ast.TypeExpression{Token: p.curToken, Form: ast.GroupedType}
	if p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		return group
	}
	p.nextToken()
	member := p.parseType()
	if member == nil || !p.expectPeek(token.RPAREN) {
		return nil
	}
	group.Arguments = []*ast.TypeExpression{member}
	return group
}

func (p *Parser) parseFunctionType() *ast.TypeExpression {
	fn := &ast.TypeExpression{Token: p.curToken, Form: ast.FunctionType}
	if !p.expectPeek(token.LPAREN) {
		return nil
	}
	if !p.peekTokenIs(token.RPAREN) && !p.parseTypeParameters(fn) {
		return nil
	}
	if !p.expectPeek(token.RPAREN) || !p.expectPeek(token.ARROW) {
		return nil
	}
	p.nextToken()
	fn.Result = p.parseType()
	if fn.Result == nil {
		return nil
	}
	return fn
}

func (p *Parser) parseTypeParameters(fn *ast.TypeExpression) bool {
	for {
		p.nextToken()
		byName := p.isLazyTypeParameter()
		if byName {
			p.nextToken()
		}
		typ := p.parseType()
		if typ == nil {
			return false
		}
		fn.Parameters = append(fn.Parameters, ast.TypeParameter{Type: typ, ByName: byName})
		if !p.peekTokenIs(token.COMMA) {
			return true
		}
		p.nextToken()
	}
}

func (p *Parser) isLazyTypeParameter() bool {
	if p.curToken.Literal != "lazy" {
		return false
	}
	switch p.peekToken.Type {
	case token.IDENT, token.LPAREN, token.FUNCTION:
		return true
	default:
		return false
	}
}
