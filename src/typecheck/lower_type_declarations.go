package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
)

// Type declarations are installed by successful checking, like macros.
// The interpreter receives only the Unit statement value, not a runtime name.
func erasedTypeDeclaration(tok token.Token, span token.Span) ast.Statement {
	value := &ast.UnitLiteral{Token: tok}
	ast.SetSpan(value, span)
	stmt := &ast.ExpressionStatement{Token: tok, Expression: value}
	ast.SetSpan(stmt, span)
	return stmt
}
