package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Normalize named functions and methods to the same callable representation.
// The previous qualified fn syntax remains accepted for compatibility.
func (p *Parser) parseNamedCallableDeclaration() ast.Statement {
	open := p.curToken
	p.nextToken()
	name := p.curToken
	if open.Literal == "method" {
		receiver := p.parseTypeAtom()
		if receiver == nil || !p.expectPeek(token.DOT) || !p.expectPeek(token.IDENT) { return nil }
		if node := p.parseMethodBody(open, receiver, p.curToken); node != nil { return node }
		return nil
	}
	if p.peekTokenIs(token.DOT) {
		receiver := &ast.TypeExpression{Token: name, Form: ast.NamedType}
		p.locate(receiver, name.Span)
		p.nextToken()
		if !p.expectPeek(token.IDENT) { return nil }
		if node := p.parseMethodBody(open, receiver, p.curToken); node != nil { return node }
		return nil
	}
	fn := p.parseDeclaredFunction(open)
	if fn == nil { return nil }
	binding := open
	binding.Type, binding.Literal = token.LET, "let"
	return &ast.LetStatement{Token: binding, Name: identifier(name), Value: fn}
}

func (p *Parser) parseDeclaredFunction(open token.Token) *ast.FunctionLiteral {
	header, ok := p.parseCallableHeader(token.FUNCTION)
	if !ok { return nil }
	body := p.parseCallableBody()
	if body == nil { return nil }
	fnToken := open
	fnToken.Type, fnToken.Literal = token.FUNCTION, "fn"
	fn := &ast.FunctionLiteral{Token: fnToken, TypeParameters: header.typeParams,
		Parameters: header.params, ReturnType: header.result, Body: body}
	p.locate(fn, open.Span)
	if p.peekTokenIs(token.SEMICOLON) { p.nextToken() }
	return fn
}

func (p *Parser) parseMethodBody(open token.Token, receiver *ast.TypeExpression, name token.Token) *ast.MethodStatement {
	fn := p.parseDeclaredFunction(open)
	if fn == nil { return nil }
	hidden := name
	hidden.Literal = "$method$" + receiver.String() + "." + name.Literal
	node := &ast.MethodStatement{Token: open, Receiver: receiver, Name: name, Binding: identifier(hidden), Function: fn}
	p.locate(node, open.Span)
	return node
}
