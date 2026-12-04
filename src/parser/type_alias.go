package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// type is contextual in declarations; the existing type(value) builtin
// remains an ordinary identifier call.
func (p *Parser) typeAliasStart() bool {
	return p.curTokenIs(token.IDENT) && p.curToken.Literal == "type" && p.peekTokenIs(token.IDENT)
}

func (p *Parser) parseTypeAlias() ast.Statement {
	node := &ast.TypeAliasStatement{Token: p.curToken}
	p.nextToken()
	node.Name = p.curToken
	if !p.expectPeek(token.ASSIGN) {
		return nil
	}
	p.nextToken()
	node.Target = p.parseType()
	if node.Target == nil {
		return nil
	}
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return node
}
