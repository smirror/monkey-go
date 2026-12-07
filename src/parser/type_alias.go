package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// type is contextual in declarations; type(value) remains a builtin call.
func (p *Parser) typeAliasStart() bool {
	return p.curTokenIs(token.IDENT) && p.curToken.Literal == "type" && p.peekTokenIs(token.IDENT)
}

func (p *Parser) parseTypeAlias() ast.Statement {
	open := p.curToken
	p.nextToken()
	name := p.curToken
	params, ok := p.parseOptionalGenericParameters(token.FUNCTION)
	if !ok || !p.expectPeek(token.ASSIGN) { return nil }
	p.nextToken()
	if p.curTokenIs(token.IDENT) && p.peekTokenIs(token.LBRACE) {
		switch p.curToken.Literal {
		case "struct":
			return p.parseStructBody(&ast.StructStatement{Token:p.curToken, Name:name, TypeParameters:params})
		case "enum":
			return p.parseEnumBody(&ast.EnumStatement{Token:p.curToken, Name:name, TypeParameters:params})
		case "interface":
			if len(params) != 0 {
				p.addError("generic interface declarations are not supported yet", name)
				return nil
			}
			return p.parseInterfaceBody(&ast.InterfaceStatement{Token:p.curToken, Name:name})
		}
	}
	if len(params) != 0 {
		p.addError("generic type aliases are not supported yet", name)
		return nil
	}
	node := &ast.TypeAliasStatement{Token:open, Name:name, Target:p.parseType()}
	if node.Target == nil { return nil }
	if p.peekTokenIs(token.SEMICOLON) { p.nextToken() }
	return node
}
