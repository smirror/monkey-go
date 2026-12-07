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
	return p.parseInterfaceBody(node)
}

func (p *Parser) parseInterfaceBody(node *ast.InterfaceStatement) ast.Statement {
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

// Canonical requirements use the same parameter syntax as method bodies,
// with an explicit receiver and a return type but no implementation.
func (p *Parser) parseInterfaceMethod() (ast.InterfaceMethod,bool) {
	p.nextToken()
	start := p.curToken
	legacy := p.curTokenIs(token.FUNCTION) || (p.curTokenIs(token.IDENT) && p.curToken.Literal=="method" && p.peekTokenIs(token.IDENT))
	if legacy {
		if !p.expectPeek(token.IDENT) { return ast.InterfaceMethod{},false }
	} else if !p.curTokenIs(token.IDENT) {
		p.addError("expected method name in interface", p.curToken)
		return ast.InterfaceMethod{},false
	}
	name := p.curToken
	signature := &ast.TypeExpression{Token:start,Form:ast.FunctionType}
	if !p.expectPeek(token.LPAREN) { return ast.InterfaceMethod{},false }
	if legacy {
		// Compatibility syntax excludes the receiver and parameter names.
		if !p.peekTokenIs(token.RPAREN) && !p.parseTypeParameters(signature) { return ast.InterfaceMethod{},false }
		if !p.expectPeek(token.RPAREN) { return ast.InterfaceMethod{},false }
	} else if !p.parseRequirementParameters(signature) {
		return ast.InterfaceMethod{},false
	}
	if !p.expectPeek(token.ARROW) { return ast.InterfaceMethod{},false }
	p.nextToken()
	signature.Result=p.parseType()
	if signature.Result==nil { return ast.InterfaceMethod{},false }
	p.locate(signature,start.Span)
	return ast.InterfaceMethod{Name:name,Signature:signature},true
}

func (p *Parser) parseRequirementParameters(signature *ast.TypeExpression) bool {
	params := p.parseFunctionParameters(token.FUNCTION)
	if !p.curTokenIs(token.RPAREN) { return false }
	if len(params)==0 || params[0].Value!="self" || params[0].Annotation!=nil || params[0].ByName {
		p.addError("interface method requires self as its first parameter", p.curToken)
		return false
	}
	seen := map[string]bool{"self":true}
	for _, param := range params[1:] {
		if param.Annotation==nil || param.Annotation.Form==ast.ImplType || seen[param.Value] {
			p.addError("interface method requires unique, explicitly typed parameters",param.Token)
			return false
		}
		seen[param.Value]=true
		signature.Parameters=append(signature.Parameters,ast.TypeParameter{Type:param.Annotation,ByName:param.ByName})
	}
	return true
}
