package engine

import (
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/object"
	"monkey-go/src/token"
)

// Both loaders use the same final-map contract. Build references, not copies
// of initializers, so closures, initialization order and type exports follow
// the same rules as a handwritten map. Do this only on import: checking the
// source file directly must not treat a heterogeneous namespace as a value.
func prepareModule(name modulePath, source string, typed bool) (*ast.Program, []*ast.HoleExpression, []diagnostic.Diagnostic) {
	program, holes, reports := prepare(token.Source{Name: string(name), Text: source}, object.NewEnvironment(), typed)
	if len(reports) != 0 || len(program.Exports) == 0 {
		return program, holes, reports
	}
	opening := token.Token{Type: token.LBRACE, Literal: "{", Span: program.Exports[0].Span}
	table := &ast.HashMapLiteral{Token: opening}
	for _, name := range program.Exports {
		keyToken := name
		keyToken.Type = token.STRING
		key := &ast.StringLiteral{Token: keyToken, Value: name.Literal}
		ref := &ast.Identifier{Token: name, Value: name.Literal}
		ast.SetSpan(key, name.Span)
		ast.SetSpan(ref, name.Span)
		table.Pairs = append(table.Pairs, ast.HashLiteralPair{Key: key, Value: ref})
	}
	stmt := &ast.ExpressionStatement{Token: opening, Expression: table}
	ast.SetSpan(table, opening.Span)
	ast.SetSpan(stmt, opening.Span)
	program.Statements = append(program.Statements, stmt)
	return program, holes, nil
}
