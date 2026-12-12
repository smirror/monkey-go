package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Normalize named functions and methods to the same callable representation.
func (p *Parser) parseNamedCallableDeclaration() ast.Statement {
	open := p.curToken
	var receiverParams []*ast.TypeExpression
	if open.Literal=="method"&&p.peekTokenIs(token.LBRACKET){
		var ok bool
		receiverParams,ok=p.parseGenericParameterNames()
		if !ok{return nil}
	}
	p.nextToken()
	name := p.curToken
	if open.Literal == "method" {
		receiver := p.parseMemberTypeAtom()
		if receiver == nil || !p.expectPeek(token.DOT) || !p.expectPeek(token.IDENT) { return nil }
		if node := p.parseMethodBody(open, receiver, p.curToken); node != nil {node.ReceiverParameters=receiverParams;return node}
		return nil
	}
	var owner,member token.Token
	if p.peekTokenIs(token.DOT){
		owner=name
		p.nextToken()
		if !p.expectPeek(token.IDENT){return nil}
		member=p.curToken
		name=member
	}
	fn := p.parseDeclaredFunction(open)
	if fn == nil { return nil }
	binding := open
	binding.Type, binding.Literal = token.LET, "let"
	node:=&ast.LetStatement{Token: binding, Name: identifier(name), Value: fn}
	if owner.Literal!=""{
		for _,param:=range fn.Parameters{
			if param.Value=="self"&&param.Annotation==nil{
				p.addError("associated functions do not have an implicit self parameter; use method",param.Token)
				return nil
			}
		}
		p.associateDeclaration(node,owner,member)
	}
	return node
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
