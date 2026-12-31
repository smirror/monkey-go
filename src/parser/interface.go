package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) interfaceDeclarationStart() bool {
	return p.curTokenIs(token.IDENT) && p.curToken.Literal == "interface" && p.peekTokenIs(token.IDENT)
}

// Compositions use the same comma separators as method requirements.
func (p *Parser) parseInterfaceDeclaration() ast.Statement {
	node := &ast.InterfaceStatement{Token: p.curToken}
	p.nextToken()
	node.Name = p.curToken
	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	for !p.peekTokenIs(token.RBRACE) {
		if !p.parseInterfaceMember(node) {
			return nil
		}
		if p.peekTokenIs(token.RBRACE) {
			break
		}
		if !p.parseInterfaceSeparator(len(node.Embedded) != 0) {
			return nil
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

func (p *Parser) parseInterfaceSeparator(embedded bool) bool {
	if !p.peekTokenIs(token.COMMA) && !p.peekTokenIs(token.SEMICOLON) {
		p.peekError(token.COMMA)
		return false
	}
	p.nextToken()
	if !embedded && p.curTokenIs(token.COMMA) {
		return true // A trailing comma is optional for method signatures.
	}
	entry := "interface method"
	if embedded {
		entry = "embedded interface"
	}
	if p.peekTokenIs(token.RBRACE) {
		p.addError("remove the trailing '"+p.curToken.Literal+"' after the last "+entry, p.curToken)
	} else if p.curTokenIs(token.SEMICOLON) {
		p.addError("replace ';' with ',' between "+entry+"s", p.curToken)
	}
	return true
}

func (p *Parser) parseInterfaceMember(node *ast.InterfaceStatement) bool {
	if !p.expectPeek(token.IDENT) {
		return false
	}
	method := p.peekTokenIs(token.LPAREN)
	if method && len(node.Embedded) != 0 || !method && len(node.Methods) != 0 {
		p.addError("cannot mix embedded interfaces and method signatures; declare the methods in a separate interface", p.curToken)
		return false
	}
	if !method {
		part := p.parseConstraintName()
		if part == nil {
			return false
		}
		node.Embedded = append(node.Embedded, part)
		return true
	}
	m, ok := p.parseInterfaceMethod()
	if ok {
		node.Methods = append(node.Methods, m)
	}
	return ok
}

// Canonical requirements use the same parameter syntax as method bodies,
// with an explicit receiver and a return type but no implementation.
func (p *Parser) parseInterfaceMethod() (ast.InterfaceMethod, bool) {
	name := p.curToken
	signature := &ast.TypeExpression{Token: name, Form: ast.FunctionType}
	if !p.expectPeek(token.LPAREN) || !p.parseRequirementParameters(signature) {
		return ast.InterfaceMethod{}, false
	}
	if !p.expectPeek(token.ARROW) {
		return ast.InterfaceMethod{}, false
	}
	p.nextToken()
	signature.Result = p.parseType()
	if signature.Result == nil {
		return ast.InterfaceMethod{}, false
	}
	p.locate(signature, name.Span)
	return ast.InterfaceMethod{Name: name, Signature: signature}, true
}

func (p *Parser) parseRequirementParameters(signature *ast.TypeExpression) bool {
	params := p.parseFunctionParameters(token.FUNCTION)
	if !p.curTokenIs(token.RPAREN) || !p.validRequirementReceiver(params) {
		return false
	}
	seen := map[string]bool{"self": true}
	for _, param := range params[1:] {
		if param.Annotation == nil || seen[param.Value] {
			p.addError("interface method requires unique, explicitly typed parameters", param.Token)
			return false
		}
		seen[param.Value] = true
		signature.Parameters = append(signature.Parameters, ast.TypeParameter{Type: param.Annotation, ByName: param.ByName})
	}
	return true
}

func (p *Parser) validRequirementReceiver(params []*ast.Identifier) bool {
	if len(params) == 0 || params[0].Value != "self" {
		p.addError("interface method requires self as its first parameter", p.curToken)
		return false
	}
	if params[0].Annotation != nil || params[0].ByName {
		p.addError("interface method requires eager self without a type annotation", params[0].Token)
		return false
	}
	return true
}
