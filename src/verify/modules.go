package verify

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

// Binding IDs are local to each checked source. Switch tables only after
// evaluating call arguments in the caller's unit.
type proofUnit struct {
	checked   *typecheck.Result
	analysis  *semantic.Analysis
	functions map[semantic.BindingID]function
	constants map[semantic.BindingID]*ast.LetStatement
	callbacks map[semantic.BindingID]ast.Expression
	imports   map[semantic.BindingID]types.ID
	id        types.ID
	exports   map[string]semantic.BindingID
}

func acceptedUnit(r *typecheck.Result) bool {
	if r == nil || r.Next == nil {
		return false
	}
	if len(r.Diagnostics) != 0 || r.Analysis == nil {
		return false
	}
	return r.Analysis.Next != nil && r.Analysis.Program != nil
}

func newProofUnit(r *typecheck.Result) *proofUnit {
	u := &proofUnit{checked: r, analysis: r.Analysis, functions: make(map[semantic.BindingID]function), constants: make(map[semantic.BindingID]*ast.LetStatement), imports: make(map[semantic.BindingID]types.ID)}
	u.callbacks = make(map[semantic.BindingID]ast.Expression)
	u.collectFunctions()
	for decl := range r.Analysis.RootModuleImports {
		id := u.analysis.Declarations[decl.Name]
		u.imports[id] = u.analysis.BindingTypes[id].ID()
	}
	return u
}

func (e *encoder) linkModules(snapshots []typecheck.ModuleSnapshot) error {
	e.units = []*proofUnit{e.proofUnit}
	seen := make(map[types.ID]bool)
	for _, snapshot := range snapshots {
		if !acceptedUnit(snapshot.Checked) || !snapshot.Layout.IsModuleNamespace() {
			return fmt.Errorf("invalid checked module snapshot")
		}
		unit := newProofUnit(snapshot.Checked)
		unit.id = snapshot.Layout.ID()
		if seen[unit.id] {
			return fmt.Errorf("duplicate checked module")
		}
		seen[unit.id] = true
		if err := unit.linkExports(snapshot.Layout); err != nil {
			return err
		}
		e.units = append(e.units, unit)
	}
	e.collectWitnesses()
	return nil
}

func (e *encoder) collectWitnesses() {
	for _, u := range e.units {
		for _, w := range u.analysis.ConstraintWitnesses {
			e.witnesses = append(e.witnesses, checkedWitness{w, u})
		}
	}
}

func (u *proofUnit) linkExports(layout *types.Type) error {
	fields := layout.Fields()
	if len(fields) == 0 {
		return nil
	}
	stmts := u.analysis.Program.Statements
	if len(stmts) == 0 {
		return fmt.Errorf("missing module exports")
	}
	end, ok := stmts[len(stmts)-1].(*ast.ExpressionStatement)
	if !ok {
		return fmt.Errorf("missing module export tuple")
	}
	tuple, ok := end.Expression.(*ast.TupleLiteral)
	if !ok || !tuple.ModuleExports {
		return fmt.Errorf("invalid module export tuple")
	}
	return u.indexExports(fields, tuple.Elements)
}

func (u *proofUnit) indexExports(fields []types.Field, values []ast.Expression) error {
	u.exports = make(map[string]semantic.BindingID)
	for _, value := range values {
		name, named := value.(*ast.Identifier)
		if named && u.analysis.TypeExports[name] {
			continue
		}
		if len(fields) == 0 || !types.Equal(fields[0].Type, u.analysis.Types[value]) {
			return fmt.Errorf("module export type mismatch")
		}
		if named {
			u.exports[fields[0].Name] = u.analysis.References[name].Binding
		}
		fields = fields[1:]
	}
	if len(fields) != 0 {
		return fmt.Errorf("missing checked exports")
	}
	return nil
}

// Only direct immutable root imports refer to already initialized units.
// In particular, import(...).member() in a function has a runtime effect.
func (e *encoder) exported(field *ast.FieldExpression) (*proofUnit, semantic.BindingID) {
	name, ok := field.Left.(*ast.Identifier)
	if !ok {
		return nil, 0
	}
	id := e.imports[e.analysis.References[name].Binding]
	if id == "" {
		return nil, 0
	}
	for _, u := range e.units {
		if u.id == id {
			return u, u.exports[field.Name.Literal]
		}
	}
	return nil, 0
}

func (e *encoder) memberBinding(field *ast.FieldExpression) (*proofUnit, semantic.BindingID) {
	id, owner := e.checked.AssociatedReference(field)
	if id != 0 {
		return e.proofUnit, id
	}
	if owner == "" {
		return e.exported(field)
	}
	for _, u := range e.units {
		if id := u.checked.Next.AssociatedBinding(owner, field.Name.Literal); id != 0 {
			return u, id
		}
	}
	return nil, 0
}

func (e *encoder) importedMethod(m types.ModuleMethod) function {
	for _, u := range e.units[1:] {
		if id := u.checked.Next.MethodBinding(m); id != 0 {
			return u.functions[id]
		}
	}
	return function{}
}
func (e *encoder) memberConstant(field *ast.FieldExpression, t *types.Type, u *proofUnit, id semantic.BindingID) (term, error) {
	decl := u.constants[id]
	if decl == nil {
		return term{}, unsupported(field, "missing checked constant declaration")
	}
	caller := e.proofUnit
	e.proofUnit = u
	defer func() { e.proofUnit = caller }()
	return e.checkedConstant(decl, t)
}
