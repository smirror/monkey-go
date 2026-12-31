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
		slices.EqualFunc(old.layout.Fields(), next.layout.Fields(), sameEditField)
}

func sameEditField(a, b types.Field) bool {
	return a.Name == b.Name && types.Equal(a.Type, b.Type)
}

func editAnalysis(plan *checkedModule) *semantic.Analysis {
	if plan == nil || plan.checked == nil {
		return nil
	}
	return plan.checked.Analysis
}

func editSurfaceEligible(plan *checkedModule) bool {
	a := editAnalysis(plan)
	if a == nil || len(plan.checked.Imports) != len(a.RootModuleImports) {
		return false
	}
	return editValueNamespace(plan) && editModuleBody(a, plan.layout.Fields())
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
	return validModulePath(plan.layout.ModulePath()) &&
		!hasEditMembers(plan.layout.PublicModuleMembers()) &&
		len(plan.constants) == 0 && len(plan.checked.Analysis.TypeExports) == 0
}

func hasEditMembers(m types.ModuleMembers) bool {
	return len(m.Methods) != 0 || len(m.Impls) != 0 || len(m.Associated) != 0
}

func editDeclarations(a *semantic.Analysis, stmts []ast.Statement) map[string]semantic.BindingID {
	locals := make(map[string]semantic.BindingID)
	for _, stmt := range stmts {
		decl, ok := stmt.(*ast.LetStatement)
		if !ok || !plainEditDeclaration(decl) {
			return nil
		}
		id := a.Declarations[decl.Name]
		if locals[decl.Name.Value] != 0 || !editBinding(a, decl, id) {
			return nil
		}
		locals[decl.Name.Value] = id
	}
	return locals
}

func plainEditDeclaration(decl *ast.LetStatement) bool {
	return decl.Name != nil && !decl.Mutable && !decl.Constant && decl.AssociatedType == nil
}

func editBinding(a *semantic.Analysis, decl *ast.LetStatement, id semantic.BindingID) bool {
	if id == 0 {
		return false
	}
	t := a.BindingTypes[id]
	if a.RootModuleImports[decl] {
		return t.IsModuleNamespace()
	}
	return monomorphicEditFunction(decl.Value) && editFunction(t)
}

func monomorphicEditFunction(expr ast.Expression) bool {
	fn, ok := expr.(*ast.FunctionLiteral)
	return ok && len(fn.TypeParameters) == 0
}

func editFunction(t *types.Type) bool {
	return t.Kind() == types.Function && !slices.ContainsFunc(t.Parameters(), unsupportedEditParameter) &&
		editScalar(t.Arguments()[0])
}

func unsupportedEditParameter(p types.Parameter) bool {
	return p.ByName || !editScalar(p.Type)
}

func editScalar(t *types.Type) bool {
	switch t.Kind() {
	case types.Integer, types.Boolean, types.Unit, types.String:
		return true
	}
	return false
}

func editExportTuple(stmt ast.Statement) *ast.TupleLiteral {
	expr, ok := stmt.(*ast.ExpressionStatement)
	if !ok {
		return nil
	}
	tuple, ok := expr.Expression.(*ast.TupleLiteral)
	if !ok || !tuple.ModuleExports {
		return nil
	}
	return tuple
}

func editExports(a *semantic.Analysis, stmt ast.Statement, locals map[string]semantic.BindingID, fields []types.Field) bool {
	tuple := editExportTuple(stmt)
	if tuple == nil || len(tuple.Elements) != len(fields) {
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
		editExportType(a.BindingTypes[local], field.Type)
}

func editExportType(local, exported *types.Type) bool {
	return exported.Kind() == types.Function && types.Equal(local, exported)
}
