package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// impl Type: Interface { name(self, ...) { ... } }
func (p *Parser) parseImplDeclaration() ast.Statement {
	node := &ast.ImplStatement{Token: p.curToken}
	if p.peekTokenIs(token.LBRACKET){
		var ok bool
		node.ReceiverParameters,ok=p.parseGenericParameterNames()
		if !ok{return nil}
	}
	p.nextToken()
	receiver := p.parseTypeAtom()
	if receiver == nil { return nil }
	node.Receiver = receiver
	if !p.expectPeek(token.COLON) || !p.expectPeek(token.IDENT) { return nil }
	node.Contract=p.parseConstraintName()
	if node.Contract==nil {return nil}
	hidden := p.curToken
	hidden.Literal = "$impl$" + receiver.String() + ":" + node.Contract.String()
	node.Binding = identifier(hidden)
	if !p.expectPeek(token.LBRACE) { return nil }
	for !p.peekTokenIs(token.RBRACE) {
		if !p.expectPeek(token.IDENT) { return nil }
		open := p.curToken
		copyReceiver := *receiver
		method := p.parseMethodBody(open, &copyReceiver, p.curToken)
		if method == nil { return nil }
		method.ReceiverParameters=node.ReceiverParameters
		node.Methods = append(node.Methods, method)
	}
	if !p.expectPeek(token.RBRACE) { return nil }
	if p.peekTokenIs(token.SEMICOLON) { p.nextToken() }
	return node
}
