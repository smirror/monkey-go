package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Named macro syntax enters the same registration and hygiene pipeline as
// the original top-level let binding of a macro literal.
func (p *Parser) parseNamedMacroDeclaration() ast.Statement {
	open := p.curToken
	p.nextToken()
	name := p.curToken
	header, ok := p.parseCallableHeader(token.MACRO)
	if !ok { return nil }
	body := p.parseCallableBody()
	if body == nil { return nil }
	literal := &ast.MacroLiteral{Token:open, Parameters:header.params, Body:body}
	p.locate(literal,open.Span)
	if p.peekTokenIs(token.SEMICOLON) { p.nextToken() }
	binding := open
	binding.Type, binding.Literal = token.LET, "let"
	return &ast.LetStatement{Token:binding, Name:identifier(name), Value:literal}
}
