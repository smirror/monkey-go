package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

func (p *Parser) parseLetStatement() ast.Statement {
	opening := p.curToken
	if p.peekTokenIs(token.LPAREN) {
		p.nextToken()
		return p.parseDestructure(opening, false)
	}
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	mutable := p.consumeLetMut()
	if p.curTokenIs(token.LPAREN) || p.structPatternStart() {
		return p.parseDestructure(opening, mutable)
	}
	return p.parseNamedLet(opening, mutable)
}

// mut is contextual: let mut = ... remains a binding named mut.
func (p *Parser) consumeLetMut() bool {
	if p.curToken.Literal != "mut" {
		return false
	}
	switch p.peekToken.Type {
	case token.IDENT, token.LPAREN:
		p.nextToken()
		return true
	default:
		return false
	}
}

func (p *Parser) parseConstStatement() ast.Statement {
	opening := p.curToken
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	if p.peekTokenIs(token.DOT){
		owner:=p.curToken
		p.nextToken()
		if !p.expectPeek(token.IDENT){return nil}
		member:=p.curToken
		node,ok:=p.parseNamedLet(opening,false).(*ast.LetStatement)
		if !ok{return nil}
		p.associateDeclaration(node,owner,member)
		return node
	}
	return p.parseNamedLet(opening, false)
}

func(p *Parser) associateDeclaration(node *ast.LetStatement,owner,member token.Token){
	node.AssociatedType=&ast.TypeExpression{Token:owner,Form:ast.NamedType}
	ast.SetSpan(node.AssociatedType,owner.Span)
	node.AssociatedName=member
	hidden:="$associated$"+owner.Literal+"."+member.Literal
	node.Name.Value=hidden
	node.Name.Token.Literal=hidden
}

func (p *Parser) parseNamedLet(opening token.Token, mutable bool) ast.Statement {
	stmt := &ast.LetStatement{Token: opening, Mutable: mutable, Constant: opening.Type == token.CONST, Name: identifier(p.curToken)}
	if p.peekTokenIs(token.COLON) && !p.parseBindingType(stmt.Name) {
		return nil
	}
	if !p.expectPeek(token.ASSIGN) {
		return nil
	}
	p.nextToken()
	stmt.Value = p.parseStatementValue()
	if stmt.Value == nil {
		return nil
	}
	return stmt
}
