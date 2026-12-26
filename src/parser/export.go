package parser

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// export is contextual. Calls, bindings and field names spelled export
// continue to use the ordinary identifier grammar.
func (p *Parser) exportStart() bool {
	if !p.curTokenIs(token.IDENT) || p.curToken.Literal != "export" {
		return false
	}
	switch p.peekToken.Type {
	case token.LET, token.CONST, token.FUNCTION, token.MACRO:
		return true
	case token.IDENT:
		switch p.peekToken.Literal {
		case "struct", "enum", "interface", "alias", "type", "impl", "method":
			return true
		}
	}
	return false
}

func (p *Parser) parseStatementOrExport(top *ast.Program) ast.Statement {
	if !p.exportStart() {
		return p.parseStatement()
	}
	prefix := p.curToken
	p.nextToken()
	decl := p.parseStatement()
	if decl == nil {
		return nil
	}
	if top == nil {
		p.addError("export requires a top-level declaration", prefix)
		return decl
	}
	name, ok := exportName(decl)
	if !ok {
		p.addError("export requires a named function, binding or type declaration", prefix)
		return decl
	}
	top.Exports = append(top.Exports, name)
	return decl
}

func exportName(decl ast.Statement) (token.Token, bool) {
	switch d := decl.(type) {
	case *ast.LetStatement:
		_, macro := d.Value.(*ast.MacroLiteral)
		return d.Name.Token, !macro
	case *ast.StructStatement:
		return d.Name, true
	case *ast.EnumStatement:
		return d.Name, true
	case *ast.InterfaceStatement:
		return d.Name, true
	case *ast.TypeAliasStatement:
		return d.Name, true
	}
	return token.Token{}, false
}

func (p *Parser) checkExportDeclarations(program *ast.Program) {
	if len(program.Exports) == 0 {
		return
	}
	seen := make(map[string]token.Token)
	for _, name := range program.Exports {
		if _, ok := seen[name.Literal]; ok {
			p.addError("duplicate module export "+name.Literal, name)
		}
		seen[name.Literal] = name
	}
	p.checkExportShadowing(program, seen)
	last := program.Statements[len(program.Statements)-1]
	if expr, ok := last.(*ast.ExpressionStatement); ok {
		if table, ok := expr.Expression.(*ast.HashMapLiteral); ok {
			p.addError("use either export declarations or a final export map, not both", table.Token)
		}
	}
}

// The final namespace reads each exported binding by name. A later private
// declaration must never silently replace a public declaration of that name.
func (p *Parser) checkExportShadowing(program *ast.Program, public map[string]token.Token) {
	check := func(name token.Token) {
		if prior, ok := public[name.Literal]; ok && name.Span.Start.Offset > prior.Span.Start.Offset {
			p.addError("cannot redeclare exported name "+name.Literal, name)
		}
	}
	for _, stmt := range program.Statements {
		if group, ok := stmt.(*ast.DestructureStatement); ok {
			for _, id := range group.Pattern.Binders() {
				check(id.Token)
			}
			continue
		}
		name, _ := exportName(stmt)
		check(name)
	}
}
