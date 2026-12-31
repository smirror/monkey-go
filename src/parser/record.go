package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) structDeclarationStart() bool {
	return p.curTokenIs(token.IDENT) && p.curToken.Literal == "struct" && p.peekTokenIs(token.IDENT)
}

func (p *Parser) parseStructDeclaration() ast.Statement {
	node := &ast.StructStatement{Token: p.curToken}
	p.nextToken()
	node.Name = p.curToken
	params, ok := p.parseOptionalGenericParameters(token.FUNCTION)
	if !ok {
		return nil
	}
	node.TypeParameters = params
	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	fields, ok := parseNamedFields(p, p.parseStructField)
	if !ok {
		return nil
	}
	node.Fields = fields
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return node
}

func (p *Parser) parseStructField(name token.Token) (ast.StructField, bool) {
	field := ast.StructField{Name: name, Type: p.parseType()}
	if field.Type == nil {
		return field, false
	}
	if !p.peekTokenIs(token.IDENT) || p.peekToken.Literal != "shape" {
		return field, true
	}
	p.nextToken()
	ok := p.parseFieldShape(&field)
	return field, ok
}

func (p *Parser) parseFieldShape(field *ast.StructField) bool {
	if !p.expectPeek(token.LPAREN) {
		return false
	}
	field.Shape = []*ast.TypeExpression{}
	for !p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		if !p.curTokenIs(token.INT) && !p.curTokenIs(token.IDENT) {
			p.addError("expected natural literal or parameter in shape", p.curToken)
			return false
		}
		axis := p.parseGenericArgument()
		if axis == nil {
			return false
		}
		field.Shape = append(field.Shape, axis)
		if !p.moreListItems(token.RPAREN) {
			break
		}
	}
	return p.expectPeek(token.RPAREN)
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
func (p *Parser) tryRecordLiteral() (ast.Expression, bool) {
	if p.blockHeader || !p.curTokenIs(token.IDENT) {
		return nil, false
	}
	switch p.peekToken.Type {
	case token.DOT, token.LT, token.LBRACE:
	default:
		return nil, false
	}
	before := p.checkpoint()
	start := p.curToken
	typ := p.parseTypePrimaryQualified(true)
	if typ == nil || typ.Form != ast.NamedType || !p.peekTokenIs(token.LBRACE) ||
		p.peekToken.Span.Start.Line != p.curToken.Span.End.Line ||
		len(p.errors) != len(before.parser.errors) {
		p.restore(before)
		return nil, false
	}
	node := &ast.RecordLiteral{Token: start, Type: typ}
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
