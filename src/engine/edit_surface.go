package engine

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
	"slices"
)

// Callers retain the old namespace identity and positional field accesses.
// Only the new plan's implementation may change, not its public layout.
func sameEditSurface(old, next *checkedModule) bool {
	if !editSurfaceEligible(old) || !editSurfaceEligible(next) {
		return false
	}
	return old.layout.ModulePath() == next.layout.ModulePath() &&
		slices.EqualFunc(old.layout.Fields(), next.layout.Fields(), func(a, b types.Field) bool {
			return a.Name == b.Name && types.Equal(a.Type, b.Type)
		})
}

func editSurfaceEligible(plan *checkedModule) bool {
	if plan == nil || plan.checked == nil || plan.checked.Analysis == nil {
		return false
	}
	a := plan.checked.Analysis
	if !editValueNamespace(plan) || len(plan.checked.Imports) != len(a.RootModuleImports) {
		return false
	}
	return editModuleBody(a, plan.layout.Fields())
}

func editModuleBody(a *semantic.Analysis, fields []types.Field) bool {
	if a.Program == nil || len(a.Program.Statements) == 0 {
		return false
	}
	stmts := a.Program.Statements
	last := len(stmts) - 1
	locals := editDeclarations(a, stmts[:last])
	return locals != nil && editExports(a, stmts[last], locals, fields)
}

// Type exports and members are not represented by namespace fields.
func editValueNamespace(plan *checkedModule) bool {
	members := plan.layout.PublicModuleMembers()
	return validModulePath(plan.layout.ModulePath()) &&
		len(members.Methods) == 0 && len(members.Impls) == 0 && len(members.Associated) == 0 &&
		len(plan.constants) == 0 && len(plan.checked.Analysis.TypeExports) == 0
}

func editDeclarations(a *semantic.Analysis, stmts []ast.Statement) map[string]semantic.BindingID {
	locals := make(map[string]semantic.BindingID)
	for _, stmt := range stmts {
		decl, ok := stmt.(*ast.LetStatement)
		if !ok || decl.Name == nil || locals[decl.Name.Value] != 0 {
			return nil
		}
		id := a.Declarations[decl.Name]
		if id == 0 || !editDeclaration(a, decl, id) {
			return nil
		}
		locals[decl.Name.Value] = id
	}
	return locals
}

func editDeclaration(a *semantic.Analysis, decl *ast.LetStatement, id semantic.BindingID) bool {
	if decl.Mutable || decl.Constant || decl.AssociatedType != nil {
		return false
	}
	t := a.BindingTypes[id]
	if a.RootModuleImports[decl] {
		return t.IsModuleNamespace()
	}
	fn, ok := decl.Value.(*ast.FunctionLiteral)
	return ok && len(fn.TypeParameters) == 0 && editFunction(t)
}

func editFunction(t *types.Type) bool {
	if t.Kind() != types.Function {
		return false
	}
	for _, p := range t.Parameters() {
		if p.ByName || !editScalar(p.Type) {
			return false
		}
	}
	return editScalar(t.Arguments()[0])
}

func editScalar(t *types.Type) bool {
	switch t.Kind() {
	case types.Integer, types.Boolean, types.Unit, types.String:
		return true
	}
	return false
}

func editExports(a *semantic.Analysis, stmt ast.Statement, locals map[string]semantic.BindingID, fields []types.Field) bool {
	expr, ok := stmt.(*ast.ExpressionStatement)
	if !ok {
		return false
	}
	tuple, ok := expr.Expression.(*ast.TupleLiteral)
	if !ok || !tuple.ModuleExports || len(tuple.Elements) != len(fields) {
		return false
	}
	for i, field := range fields {
		if !editExport(a, tuple.Elements[i], locals[field.Name], field) {
			return false
		}
	}
	return true
}

func editExport(a *semantic.Analysis, expr ast.Expression, local semantic.BindingID, field types.Field) bool {
	id, ok := expr.(*ast.Identifier)
	return ok && local != 0 && id.Value == field.Name && a.References[id].Binding == local &&
		field.Type.Kind() == types.Function && types.Equal(a.BindingTypes[local], field.Type)
}
