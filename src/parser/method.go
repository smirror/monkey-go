package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Named functions and qualified methods share a callable header and body.
// An unqualified name declares the same immutable binding as let name = fn(...).
func (p *Parser) parseNamedCallableDeclaration() ast.Statement {
	open := p.curToken
	p.nextToken()
	name := p.curToken
	var receiver *ast.TypeExpression
	if p.peekTokenIs(token.DOT) {
		receiver = &ast.TypeExpression{Token: name, Form: ast.NamedType}
		p.locate(receiver, name.Span)
		p.nextToken()
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		name = p.curToken
	}
	header, ok := p.parseCallableHeader(token.FUNCTION)
	if !ok {
		return nil
	}
	body := p.parseCallableBody()
	if body == nil {
		return nil
	}
	fn := &ast.FunctionLiteral{
		Token: open, TypeParameters: header.typeParams,
		Parameters: header.params, ReturnType: header.result, Body: body,
	}
	p.locate(fn, open.Span)
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	if receiver == nil {
		// Keep the source span of fn while normalizing the AST to an ordinary
		// let binding. All existing macro, recursion and type rules apply.
		binding := open
		binding.Type, binding.Literal = token.LET, "let"
		return &ast.LetStatement{Token: binding, Name: identifier(name), Value: fn}
	}
	hidden := name
	hidden.Literal = "$method$" + receiver.Token.Literal + "." + name.Literal
	return &ast.MethodStatement{Token: open, Receiver: receiver, Name: name, Binding: identifier(hidden), Function: fn}
}
