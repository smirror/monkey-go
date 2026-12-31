package editimpact

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Both modes must reject surfaces not described by scalar signatures. A
// namespace's Fields alone omits type exports; values can also be re-exported
// under a private declaration's name. Neither is safe to match by spelling.
func (u unit) classify(d *Definition) {
	for _, stmt := range u.checked.Analysis.Program.Statements {
		switch n := stmt.(type) {
		case *ast.LetStatement:
			u.classifyBinding(d, n)
		case *ast.TypeStatement, *ast.StructStatement, *ast.EnumStatement:
			d.Kind, d.Unknown = "layout", true
		case *ast.ExpressionStatement:
			if !u.simpleExpression(n) {
				d.Unknown = true
			}
		default:
			d.Unknown = true
		}
	}
}

func (u unit) classifyBinding(d *Definition, decl *ast.LetStatement) {
	a := u.checked.Analysis
	if a.RootModuleImports[decl] {
		return
	}
	local := a.Declarations[decl.Name]
	typ := a.BindingTypes[local]
	if decl.Constant {
		d.Kind = "constant"
		d.Unknown = d.Unknown || !scalar(typ)
		return
	}
	if decl.Mutable || !simpleFunction(typ) {
		d.Unknown = true
	}
}

func simpleFunction(t *types.Type) bool {
	if t.Kind() != types.Function {
		return false
	}
	for _, p := range t.Parameters() {
		if p.ByName || !scalar(p.Type) {
			return false
		}
	}
	return scalar(t.Arguments()[0])
}

func scalar(t *types.Type) bool {
	switch t.Kind() {
	case types.Integer, types.Boolean, types.Unit, types.String:
		return true
	}
	return false
}

func (u unit) simpleExpression(stmt *ast.ExpressionStatement) bool {
	expr := stmt.Expression
	if u.layout == nil {
		return scalar(u.checked.Analysis.Types[expr])
	}
	tuple, ok := expr.(*ast.TupleLiteral)
	if !ok || !tuple.ModuleExports {
		return false
	}
	fields := u.layout.Fields()
	if len(fields) != len(tuple.Elements) {
		return false
	}
	for i, element := range tuple.Elements {
		if !u.sameBinding(element, fields[i].Name) {
			return false
		}
	}
	return true
}

func (u unit) sameBinding(element ast.Expression, name string) bool {
	id, ok := element.(*ast.Identifier)
	if !ok || id.Value != name {
		return false
	}
	a := u.checked.Analysis
	ref := a.References[id].Binding
	for _, stmt := range a.Program.Statements {
		if decl, ok := stmt.(*ast.LetStatement); ok && a.Declarations[decl.Name] == ref {
			return !a.RootModuleImports[decl]
		}
	}
	return false
}
