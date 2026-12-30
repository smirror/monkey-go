package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// A following colon distinguishes a shorthand type from a subscript,
// call or record literal on a value named impl.
func (p *Parser) tryImpl() (ast.Statement, bool) {
	if p.receiverDeclarationStart() {
		return p.parseImplDeclaration(), true
	}
	switch p.peekToken.Type {
	case token.LBRACKET, token.LBRACE, token.LPAREN:
		before := p.checkpoint()
		p.nextToken()
		receiver := p.parseTypeAtom()
		if receiver != nil && p.peekTokenIs(token.COLON) {
			return p.parseImplBody(&ast.ImplStatement{Token: before.parser.curToken, Receiver: receiver}), true
		}
		p.restore(before)
	}
	return nil, false
}

// impl Type { ... } or impl Type: Interface { ... }.
func (p *Parser) parseImplDeclaration() ast.Statement {
	node := &ast.ImplStatement{Token: p.curToken}
	if p.peekTokenIs(token.LT) {
		var ok bool
		node.ReceiverParameters, ok = p.parseGenericParameterNames()
		if !ok {
			return nil
		}
	}
	p.nextToken()
	receiver := p.parseTypeAtom()
	if receiver == nil {
		return nil
	}
	node.Receiver = receiver
	return p.parseImplBody(node)
}

func (p *Parser) parseImplBody(node *ast.ImplStatement) ast.Statement {
	receiver := node.Receiver
	if p.peekTokenIs(token.LBRACE) {
		if len(node.ReceiverParameters) != 0 || receiver.Form != ast.NamedType ||
			receiver.Qualifier.Literal != "" || len(receiver.Arguments) != 0 {
			p.addError("inherent impl requires the declared type name without type arguments or parameters", receiver.Token)
			return nil
		}
		return p.parseInherentImpl(node)
	}
	if !p.expectPeek(token.COLON) || !p.expectPeek(token.IDENT) {
		return nil
	}
	node.Contract = p.parseConstraintName()
	if node.Contract == nil {
		return nil
	}
	hidden := p.curToken
	hidden.Literal = "$impl$" + receiver.String() + ":" + node.Contract.String()
	node.Binding = identifier(hidden)
	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	for !p.peekTokenIs(token.RBRACE) {
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		open := p.curToken
		copyReceiver := *receiver
		method := p.parseMethodBody(open, &copyReceiver, p.curToken)
		if method == nil {
			return nil
		}
		method.ReceiverParameters = node.ReceiverParameters
		node.Methods = append(node.Methods, method)
	}
	if !p.expectPeek(token.RBRACE) {
		return nil
	}
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return node
}

func (p *Parser) parseInherentImpl(node *ast.ImplStatement) ast.Statement {
	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	for !p.peekTokenIs(token.RBRACE) {
		if p.peekTokenIs(token.CONST) {
			p.nextToken()
			decl, ok := p.parseConstStatement().(*ast.LetStatement)
			if !ok || decl == nil {
				return nil
			}
			p.associateDeclaration(decl, node.Receiver.Token, decl.Name.Token)
			node.Members = append(node.Members, decl)
			continue
		}
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		name := p.curToken
		fn := p.parseDeclaredFunction(name)
		if fn == nil {
			return nil
		}
		if len(fn.Parameters) != 0 && fn.Parameters[0].Value == "self" && fn.Parameters[0].Annotation == nil {
			receiver := *node.Receiver
			method := p.methodFromFunction(name, &receiver, name, fn)
			node.Members = append(node.Members, method)
			continue
		}
		for _, param := range fn.Parameters {
			if param.Value == "self" && param.Annotation == nil {
				p.addError("self must be the first parameter of an instance method", param.Token)
				return nil
			}
		}
		binding := name
		binding.Type, binding.Literal = token.LET, "let"
		decl := &ast.LetStatement{Token: binding, Name: identifier(name), Value: fn}
		p.associateDeclaration(decl, node.Receiver.Token, name)
		p.locate(decl, name.Span)
		node.Members = append(node.Members, decl)
	}
	if !p.expectPeek(token.RBRACE) {
		return nil
	}
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return node
}
