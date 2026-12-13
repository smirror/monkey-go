package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) structDeclarationStart() bool {
	return p.curTokenIs(token.IDENT) && p.curToken.Literal == "struct" && p.peekTokenIs(token.IDENT)
}

func (p *Parser) recordLiteralStart() bool {
	return p.curTokenIs(token.IDENT) && p.curToken.Literal == "new" && p.peekTokenIs(token.IDENT)
}

func (p *Parser) parseStructDeclaration() ast.Statement {
	node := &ast.StructStatement{Token: p.curToken}
	p.nextToken()
	node.Name = p.curToken
	params, ok := p.parseOptionalGenericParameters(token.FUNCTION)
	if !ok { return nil }
	node.TypeParameters = params
	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	fields, ok := parseNamedFields(p, func(name token.Token) (ast.StructField, bool) {
		typ := p.parseType()
		return ast.StructField{Name: name, Type: typ}, typ != nil
	})
	if !ok {
		return nil
	}
	node.Fields = fields
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return node
}

func (p *Parser) parseRecordLiteral() ast.Expression {
	node := &ast.RecordLiteral{Token: p.curToken}
	p.nextToken()
	node.Type = p.parseTypeAtom()
	if node.Type == nil { return nil }
	return p.parseRecordFields(node)
}

func (p *Parser) parseRecordFields(node *ast.RecordLiteral) ast.Expression {
	restore := p.allowRecordLiteral()
	defer restore()
	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	fields, ok := parseNamedFields(p, func(name token.Token) (ast.RecordField, bool) {
		value := p.parseExpression(LOWEST)
		return ast.RecordField{Name: name, Value: value}, value != nil
	})
	if !ok {
		return nil
	}
	node.Fields = fields
	return node
}

func (p *Parser) parseFieldExpression(left ast.Expression) ast.Expression {
	node := &ast.FieldExpression{Token: p.curToken, Left: left}
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	node.Name = p.curToken
	return node
}

// A bare type qualifier followed by a same-line opening brace is a
// record literal. Probe only the type prefix; once selected, malformed
// fields are errors, not a fallback to an unrelated expression.
func (p *Parser) tryBareRecordLiteral() (ast.Expression, bool) {
	if p.blockHeader || !p.curTokenIs(token.IDENT) {
		return nil, false
	}
	switch p.peekToken.Type {
	case token.DOT, token.LBRACKET, token.LBRACE:
	default:
		return nil, false
	}
	before := p.checkpoint()
	start := p.curToken
	typ := p.parseTypeAtom()
	if typ == nil || typ.Form != ast.NamedType || !p.peekTokenIs(token.LBRACE) ||
		p.peekToken.Span.Start.Line != p.curToken.Span.End.Line ||
		len(p.errors) != len(before.parser.errors) {
		p.restore(before)
		return nil, false
	}
	node := &ast.RecordLiteral{Token: start, Type: typ, Bare: true}
	return p.parseRecordFields(node), true
}

// The outermost expression before a control-flow block cannot consume
// its opening brace as a record literal. Parentheses, argument lists,
// subscripts and other delimited expressions allow ordinary literals.
func (p *Parser) parseBlockHeader() ast.Expression {
	saved := p.blockHeader
	p.blockHeader = true
	defer func() { p.blockHeader = saved }()
	return p.parseExpression(LOWEST)
}

func (p *Parser) allowRecordLiteral() func() {
	saved := p.blockHeader
	p.blockHeader = false
	return func() { p.blockHeader = saved }
}
