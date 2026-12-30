package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"strings"
)

// These words remain identifiers in calls, bindings and member expressions.
func (p *Parser) importStart() bool {
	if !p.curTokenIs(token.IDENT) {
		return false
	}
	if !p.peekTokenIs(token.IDENT) && !p.peekTokenIs(token.STRING) {
		return false
	}
	if p.curToken.Span.End.Line != p.peekToken.Span.Start.Line {
		return false
	}
	return p.curToken.Literal == "import" || p.curToken.Literal == "from"
}

// Lower to the same immutable binding and literal import call that the
// module graph, nominal type resolver and both execution engines recognize.
func (p *Parser) parseImportStatement() ast.Statement {
	start := p.curToken
	p.nextToken()
	path, ok := p.importPath()
	if !ok {
		return nil
	}
	name := p.curToken
	var value ast.Expression = importCall(start, path)
	if start.Literal == "from" {
		if !p.peekWord("import") {
			p.addError("expected import after module path", p.peekToken)
			return nil
		}
		p.nextToken()
		keyword := p.curToken
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		name = p.curToken
		value = &ast.FieldExpression{Token: keyword, Left: value, Name: name, ImportMember: true}
		p.locate(value, start.Span)
	}
	return p.importBinding(start, name, value)
}

func (p *Parser) peekWord(word string) bool {
	return p.peekTokenIs(token.IDENT) && p.peekToken.Literal == word
}

func (p *Parser) importBinding(start, name token.Token, value ast.Expression) ast.Statement {
	if p.peekWord("as") && p.peekToken.Span.Start.Line == p.curToken.Span.End.Line {
		p.nextToken()
		if !p.expectPeek(token.IDENT) {
			return nil
		}
		name = p.curToken
	} else if name.Type == token.STRING {
		p.addError("quoted module paths require an alias: import \"path.mk\" as name", name)
		return nil
	}
	p.finishImport()
	start.Type, start.Literal = token.LET, "let"
	return &ast.LetStatement{Token: start, Name: identifier(name), Value: value}
}

func (p *Parser) finishImport() {
	switch p.peekToken.Type {
	case token.SEMICOLON:
		p.nextToken()
	case token.EOF, token.RBRACE:
	default:
		if p.peekToken.Span.Start.Line == p.curToken.Span.End.Line {
			p.addError("expected newline or semicolon after import", p.peekToken)
		}
	}
}

func (p *Parser) importPath() (token.Token, bool) {
	path := p.curToken
	if path.Type == token.STRING {
		return path, true
	}
	parts := []string{path.Literal}
	for p.peekTokenIs(token.DOT) {
		p.nextToken()
		if !p.expectPeek(token.IDENT) {
			return token.Token{}, false
		}
		parts = append(parts, p.curToken.Literal)
	}
	path.Type = token.STRING
	path.Span.End = p.curToken.Span.End
	if parts[0] == "std" && len(parts) > 1 {
		path.Literal = "std:" + strings.Join(parts[1:], "/")
	} else {
		path.Literal = strings.Join(parts, "/") + ".mk"
	}
	return path, true
}

func importCall(start, path token.Token) *ast.CallExpression {
	start.Literal = "import"
	arg := &ast.StringLiteral{Token: path, Value: path.Literal}
	ast.SetSpan(arg, path.Span)
	loader := identifier(start)
	loader.ModuleImport = true
	call := &ast.CallExpression{Token: start, Function: loader, Arguments: []ast.Expression{arg}}
	span := start.Span
	span.End = path.Span.End
	ast.SetSpan(call, span)
	return call
}
