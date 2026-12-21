package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// alias and type are contextual declaration keywords with a shared
// type-expression grammar. The checker distinguishes their identities.
// type(value) remains an ordinary builtin call.
func (p *Parser) typeAliasStart() bool {
	return p.curTokenIs(token.IDENT) && (p.curToken.Literal == "alias" || p.curToken.Literal == "type") && p.peekTokenIs(token.IDENT)
}

func (p *Parser) parseTypeAlias() ast.Statement {
	node := &ast.TypeAliasStatement{Token: p.curToken}
	p.nextToken()
	node.Name = p.curToken
	if p.peekTokenIs(token.LBRACKET) {
		p.legacyGeneric()
		return nil
	}
	if p.peekTokenIs(token.LT) {
		if node.Token.Literal != "alias" {
			p.addError("generic independent types are not supported", p.peekToken)
			return nil
		}
		var ok bool
		node.TypeParameters, ok = p.parseGenericParameterNames()
		if !ok { return nil }
	}
	if !p.expectPeek(token.ASSIGN) {
		return nil
	}
	p.nextToken()
	if p.curTokenIs(token.IDENT) && p.peekTokenIs(token.LBRACE) {
		switch p.curToken.Literal {
		case "struct", "enum", "interface":
			p.addError("use "+p.curToken.Literal+" Name { ... } for nominal declarations", p.curToken)
			return nil
		}
	}
	node.Target = p.parseType()
	if node.Target == nil {
		return nil
	}
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return node
}
