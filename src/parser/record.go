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
	return p.parseStructBody(node)
}

func (p *Parser) parseStructBody(node *ast.StructStatement) ast.Statement {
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
