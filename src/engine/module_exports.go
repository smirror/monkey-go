package engine

import (
	"monkey-go/src/ast"
	"monkey-go/src/diagnostic"
	"monkey-go/src/token"
	"slices"
)

// Typed modules keep the existing final HashMap literal syntax, but the
// statically named exports are checked positionally. This preserves each
// export's type (including quantified callables), rather than joining the
// entire namespace into a homogeneous HashMap value type.
func moduleExportProgram(program *ast.Program) (*ast.Program, []string, []diagnostic.Diagnostic) {
	count := len(program.Statements)
	if count == 0 {
		return nil, nil, moduleReports(program.Span(), "typed module must end with a literal export map")
	}
	stmt, ok := program.Statements[count-1].(*ast.ExpressionStatement)
	if !ok {
		return nil, nil, moduleReports(program.Span(), "typed module must end with a literal export map")
	}
	exports, ok := stmt.Expression.(*ast.HashMapLiteral)
	if !ok {
		return nil, nil, moduleReports(stmt.Span(), "typed module must end with a literal export map")
	}
	if site, found := moduleReturn(program); found {
		return nil, nil, moduleReports(site, "typed module cannot return before its final export map")
	}
	names, values, reports := moduleExportEntries(exports)
	if len(reports) != 0 {
		return nil, nil, reports
	}
	var result ast.Expression = &ast.TupleLiteral{Token: exports.Token, Elements: values, ModuleExports: true}
	if len(values) == 0 {
		result = &ast.UnitLiteral{Token: exports.Token}
	}
	ast.SetSpan(result, exports.Span())
	final := *stmt
	final.Expression = result
	out := *program
	out.Statements = slices.Clone(program.Statements)
	out.Statements[count-1] = &final
	return &out, names, nil
}

type moduleExportEntry struct {
	name  string
	key   *ast.StringLiteral
	value ast.Expression
}

func moduleExportEntries(exports *ast.HashMapLiteral) ([]string, []ast.Expression, []diagnostic.Diagnostic) {
	var entries []moduleExportEntry
	for _, pair := range exports.Pairs {
		expr, value := pair.Key, pair.Value
		key, ok := expr.(*ast.StringLiteral)
		if !ok || !validExportName(key.Value) {
			return nil, nil, moduleReports(expr.Span(), "typed export names must be string literals containing identifiers")
		}
		entries = append(entries, moduleExportEntry{name: key.Value, key: key, value: value})
	}
	seen := make(map[string]bool, len(entries))
	var names []string
	var values []ast.Expression
	for _, entry := range entries {
		if seen[entry.name] {
			return nil, nil, moduleReports(entry.key.Span(), "duplicate typed module export %s", entry.name)
		}
		seen[entry.name] = true
		names = append(names, entry.name)
		values = append(values, entry.value)
	}
	return names, values, nil
}

func validExportName(name string) bool {
	if name == "" || token.LookupIdent(name) != token.IDENT {
		return false
	}
	for i, ch := range name {
		if ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' {
			continue
		}
		if i > 0 && ch >= '0' && ch <= '9' {
			continue
		}
		return false
	}
	return true
}

// Module initialization has one export boundary. Return is permitted
// inside functions, but not in the module's own initialization expression,
// including expanded macros and deferred arguments at that outer boundary.
func moduleReturn(program *ast.Program) (token.Span, bool) {
	var site token.Span
	found := false
	ast.Rewrite(program, func(node ast.Node) (ast.Node, bool) {
		if found {
			return node, false
		}
		switch node.(type) {
		case *ast.FunctionLiteral, *ast.MacroLiteral:
			return node, false
		case *ast.ReturnStatement:
			site = node.Span()
			found = true
			return node, false
		default:
			return node, true
		}
	})
	return site, found
}
