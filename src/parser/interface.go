package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) interfaceDeclarationStart() bool {
	return p.curTokenIs(token.IDENT) && p.curToken.Literal=="interface" && p.peekTokenIs(token.IDENT)
}

// The requirement signature uses the existing function-type grammar,
// without a receiver, a body, or an implementation declaration.
func (p *Parser) parseInterfaceDeclaration() ast.Statement {
	node:=&ast.InterfaceStatement{Token:p.curToken}
	p.nextToken()
	node.Name=p.curToken
	if !p.expectPeek(token.LBRACE) {return nil}
	for !p.peekTokenIs(token.RBRACE) {
		m,ok:=p.parseInterfaceMethod()
		if !ok {return nil}
		node.Methods=append(node.Methods,m)
		if p.peekTokenIs(token.RBRACE) {break}
		if !p.expectPeek(token.SEMICOLON) {return nil}
	}
	if !p.expectPeek(token.RBRACE) {return nil}
	if p.peekTokenIs(token.SEMICOLON) {p.nextToken()}
	return node
}

func (p *Parser) parseInterfaceMethod() (ast.InterfaceMethod,bool) {
	if p.peekTokenIs(token.IDENT) && p.peekToken.Literal == "method" {
		p.nextToken()
	} else if !p.expectPeek(token.FUNCTION) {
		return ast.InterfaceMethod{}, false
	}
	start:=p.curToken
	if !p.expectPeek(token.IDENT) {return ast.InterfaceMethod{},false}
	name:=p.curToken
	signature:=&ast.TypeExpression{Token:start,Form:ast.FunctionType}
	if !p.expectPeek(token.LPAREN) {return ast.InterfaceMethod{},false}
	if !p.peekTokenIs(token.RPAREN) && !p.parseTypeParameters(signature) {return ast.InterfaceMethod{},false}
	if !p.expectPeek(token.RPAREN) || !p.expectPeek(token.ARROW) {return ast.InterfaceMethod{},false}
	p.nextToken()
	signature.Result=p.parseType()
	if signature.Result==nil {return ast.InterfaceMethod{},false}
	p.locate(signature,start.Span)
	return ast.InterfaceMethod{Name:name,Signature:signature},true
}
