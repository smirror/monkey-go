package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Keep both words contextual: type(value) and ordinary bindings named
// alias are unaffected. Recognize the old declaration only for migration.
func (p *Parser) typeDeclarationStart() bool {
	return p.curTokenIs(token.IDENT) && (p.curToken.Literal == "type" || p.curToken.Literal == "alias") && p.peekTokenIs(token.IDENT)
}

func (p *Parser) parseTypeDeclaration() ast.Statement {
	node := &ast.TypeStatement{Token: p.curToken, Name: p.peekToken}
	p.nextToken()
	invalid := p.recoverTypeHeader(node)
	p.nextToken()
	if p.curTokenIs(token.IDENT) && p.peekTokenIs(token.LBRACE) {
		switch p.curToken.Literal {
		case "struct", "enum", "interface":
			p.addError("use "+p.curToken.Literal+" Name { ... } for nominal declarations", p.curToken)
			return nil
		}
	}
	node.Target = p.parseType()
	if node.Target == nil || invalid {
		return nil
	}
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return node
}

// Consume an obsolete header so its base does not generate unrelated
// expression errors. Never reinterpret an old alias as a new identity.
func (p *Parser) recoverTypeHeader(node *ast.TypeStatement) bool {
	legacy := node.Token.Literal == "alias"
	generic := p.peekTokenIs(token.LT)
	if legacy {
		p.addError("alias declarations were removed; use the target type directly, or declare a distinct type with type Name Base", node.Token)
	} else if generic {
		p.addError("generic independent types are not supported; use a concrete base type", p.peekToken)
	}
	if generic {
		if _, ok := p.parseGenericParameterNames(); !ok {
			return true
		}
	}
	assignment := p.peekTokenIs(token.ASSIGN)
	if assignment {
		if !legacy && !generic {
			p.addError("remove '=' to declare an independent type: type "+node.Name.Literal+" Base", p.peekToken)
		}
		p.nextToken()
	}
	return legacy || generic || assignment
}
