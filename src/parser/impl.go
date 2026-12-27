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
	node.Receiver = p.parseTypeAtom()
	if node.Receiver == nil {
		return nil
	}
	return p.parseImplBody(node)
}

func (p *Parser) parseImplHeader(node *ast.ImplStatement) bool {
	receiver := node.Receiver
	if p.peekTokenIs(token.LBRACE) {
		if receiver.Form != ast.NamedType || receiver.Qualifier.Literal != "" {
			p.addError("inherent impl requires a local nominal type", receiver.Token)
			return false
		}
		if len(node.ReceiverParameters) != 0 && len(receiver.Arguments) == 0 {
			p.addError("use receiver parameters in the receiver type or omit them to inherit the declared parameters", receiver.Token)
			return false
		}
		return true
	}
	if !p.expectPeek(token.COLON) || !p.expectPeek(token.IDENT) {
		return false
	}
	node.Contract = p.parseConstraintName()
	if node.Contract == nil {
		return false
	}
	hidden := p.curToken
	hidden.Literal = "$impl$" + receiver.String() + ":" + node.Contract.String()
	node.Binding = identifier(hidden)
	return true
}

func (p *Parser) parseImplBody(node *ast.ImplStatement) ast.Statement {
	if !p.parseImplHeader(node) || !p.expectPeek(token.LBRACE) {
		return nil
	}
	// Explicit inherent receivers are checked by their methods. Never
	// discard an unchecked receiver by normalizing an empty block to Unit.
	if explicitInherentReceiver(node) && p.peekTokenIs(token.RBRACE) {
		p.addError("inherent impl with type arguments requires an instance method", node.Receiver.Token)
		return nil
	}
	for !p.peekTokenIs(token.RBRACE) {
		if !p.parseImplMember(node) {
			return nil
		}
	}
	p.nextToken()
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return node
}

func explicitInherentReceiver(node *ast.ImplStatement) bool {
	return node.Contract == nil && len(node.Receiver.Arguments) != 0
}

func (p *Parser) parseImplMember(node *ast.ImplStatement) bool {
	if p.peekTokenIs(token.CONST) {
		return p.parseImplConstant(node)
	}
	if !p.parseImplCallableName() {
		return false
	}
	name := p.curToken
	fn := p.parseDeclaredFunction(name)
	if fn == nil {
		return false
	}
	if node.Contract != nil || hasImplicitSelf(fn) {
		p.addImplMethod(node, name, fn)
		return true
	}
	return p.addAssociatedFunction(node, name, fn)
}

func (p *Parser) addImplMethod(node *ast.ImplStatement, name token.Token, fn *ast.FunctionLiteral) {
	receiver := *node.Receiver
	method := p.methodFromFunction(name, &receiver, name, fn)
	method.ReceiverParameters = node.ReceiverParameters
	if node.Contract != nil {
		node.Methods = append(node.Methods, method)
	} else {
		node.Members = append(node.Members, method)
	}
}

func (p *Parser) parseImplCallableName() bool {
	// The optional prefix is spelling only, not a standalone fn declaration.
	if p.peekTokenIs(token.FUNCTION) {
		p.nextToken()
		return p.expectPeek(token.IDENT)
	}
	if !p.expectPeek(token.IDENT) {
		return false
	}
	if p.peekTokenIs(token.COLON) || p.peekTokenIs(token.ASSIGN) {
		p.addError("use 'const' before an associated constant in an inherent impl", p.curToken)
		return false
	}
	return true
}

func hasImplicitSelf(fn *ast.FunctionLiteral) bool {
	if len(fn.Parameters) == 0 {
		return false
	}
	first := fn.Parameters[0]
	return first.Value == "self" && first.Annotation == nil
}

func (p *Parser) parseImplConstant(node *ast.ImplStatement) bool {
	if node.Contract != nil {
		p.addError("interface impl accepts only methods; declare constants in an inherent impl", p.peekToken)
		return false
	}
	if !p.associatedOwnerAllowed(node, p.peekToken) {
		return false
	}
	p.nextToken()
	decl, ok := p.parseConstStatement().(*ast.LetStatement)
	if !ok || decl == nil {
		return false
	}
	p.associateDeclaration(decl, node.Receiver.Token, decl.Name.Token)
	node.Members = append(node.Members, decl)
	return true
}

func (p *Parser) associatedOwnerAllowed(node *ast.ImplStatement, at token.Token) bool {
	if !explicitInherentReceiver(node) {
		return true
	}
	p.addError("only instance methods with unannotated self can specialize a receiver; declare associated members in 'impl "+node.Receiver.Token.Literal+"' without type arguments", at)
	return false
}

func (p *Parser) addAssociatedFunction(node *ast.ImplStatement, name token.Token, fn *ast.FunctionLiteral) bool {
	at := name
	if len(fn.Parameters) > 0 && fn.Parameters[0].Value == "self" {
		at = fn.Parameters[0].Token
	}
	if !p.associatedOwnerAllowed(node, at) {
		return false
	}
	for _, param := range fn.Parameters {
		if param.Value == "self" && param.Annotation == nil {
			p.addError("self must be the first parameter of an instance method", param.Token)
			return false
		}
	}
	binding := name
	binding.Type, binding.Literal = token.LET, "let"
	decl := &ast.LetStatement{Token: binding, Name: identifier(name), Value: fn}
	p.associateDeclaration(decl, node.Receiver.Token, name)
	p.locate(decl, name.Span)
	node.Members = append(node.Members, decl)
	return true
}
