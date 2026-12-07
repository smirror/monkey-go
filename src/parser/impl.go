package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// impl Type: Interface { method name(self, ...) { ... } }
func (p *Parser) parseImplDeclaration() ast.Statement {
	node := &ast.ImplStatement{Token: p.curToken}
	p.nextToken()
	receiver := &ast.TypeExpression{Token: p.curToken, Form: ast.NamedType}
	p.locate(receiver, p.curToken.Span)
	node.Receiver = receiver
	if !p.expectPeek(token.COLON) || !p.expectPeek(token.IDENT) { return nil }
	node.Contract = p.curToken
	hidden := p.curToken
	hidden.Literal = "$impl$" + receiver.Token.Literal + ":" + node.Contract.Literal
	node.Binding = identifier(hidden)
	if !p.expectPeek(token.LBRACE) { return nil }
	for !p.peekTokenIs(token.RBRACE) {
		if !p.peekTokenIs(token.IDENT) || p.peekToken.Literal != "method" {
			p.addError("expected method declaration in impl block", p.peekToken)
			return nil
		}
		p.nextToken()
		open := p.curToken
		if !p.expectPeek(token.IDENT) { return nil }
		copyReceiver := *receiver
		method := p.parseMethodBody(open, &copyReceiver, p.curToken)
		if method == nil { return nil }
		node.Methods = append(node.Methods, method)
	}
	if !p.expectPeek(token.RBRACE) { return nil }
	if p.peekTokenIs(token.SEMICOLON) { p.nextToken() }
	return node
}
