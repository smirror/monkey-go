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
