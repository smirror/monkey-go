package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// fn Type.method(self, ...) -> Result { ... } reuses the ordinary callable
// header and body. Receiver qualification is resolved during checking.
func (p *Parser) parseMethodDeclaration() ast.Statement {
	open := p.curToken
	p.nextToken()
	receiver := &ast.TypeExpression{Token:p.curToken, Form:ast.NamedType}
	p.locate(receiver,p.curToken.Span)
	if !p.expectPeek(token.DOT) || !p.expectPeek(token.IDENT) {
		return nil
	}
	name := p.curToken
	header, ok := p.parseCallableHeader(token.FUNCTION)
	if !ok {
		return nil
	}
	body := p.parseCallableBody()
	if body == nil {
		return nil
	}
	fn := &ast.FunctionLiteral{Token:open, TypeParameters:header.typeParams, Parameters:header.params, ReturnType:header.result, Body:body}
	p.locate(fn,open.Span)
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	hidden := name
	hidden.Literal = "$method$" + receiver.Token.Literal + "." + name.Literal
	return &ast.MethodStatement{Token:open, Receiver:receiver, Name:name, Binding:identifier(hidden), Function:fn}
}
