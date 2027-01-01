package effects

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

// Analyze consumes a complete accepted check and its checked module snapshots.
// Use the canonical project path for entry, not a display name. A fresh graph
// on every request makes changes to a callee visible without relying on its
// public type changing. Neither syntax nor the type session is modified.
func Analyze(entry string, root *typecheck.Result, modules []typecheck.ModuleSnapshot) (Report, error) {
	p := &project{namespaces: make(map[*types.Type]*unit), public: make(map[ID]*vertex)}
	if err := p.index(entry, root, nil); err != nil {
		return nil, err
	}
	for _, m := range modules {
		if !m.Layout.IsModuleNamespace() {
			return nil, fmt.Errorf("effects: invalid module namespace")
		}
		if err := p.index(m.Layout.ModulePath(), m.Checked, m.Layout); err != nil {
			return nil, err
		}
	}
	for _, u := range p.units {
		u.scan()
	}
	p.solve()
	out := make(Report, len(p.public))
	for id, v := range p.public {
		out[id] = v.seen
	}
	return out, nil
}

type project struct {
	graph
	units      []*unit
	namespaces map[*types.Type]*unit
	public     map[ID]*vertex
}

type unit struct {
	*project
	*semantic.Analysis
	root      *typecheck.Result
	init      *vertex
	values    map[semantic.BindingID]ast.Expression
	functions map[*ast.FunctionLiteral]*function
	bodies    []*function // stable declaration order breaks ties between equal-length paths
	decls     map[*ast.LetStatement]*vertex
	exports   map[string]ast.Expression
	reads     map[semantic.BindingID]bool
}

type function struct {
	*vertex
	unit    *unit
	literal *ast.FunctionLiteral
}

func accepted(r *typecheck.Result) bool {
	if r == nil || r.Next == nil {
		return false
	}
	return len(r.Diagnostics) == 0 && completeAnalysis(r.Analysis)
}

func completeAnalysis(a *semantic.Analysis) bool {
	if a == nil {
		return false
	}
	return a.Program != nil && a.Next != nil
}

func (p *project) index(path string, r *typecheck.Result, layout *types.Type) error {
	if path == "" || !accepted(r) {
		return fmt.Errorf("effects: need a complete checked unit for %q", path)
	}
	id := ID{path, Init}
	if _, ok := p.public[id]; ok {
		return fmt.Errorf("effects: duplicate unit %q", path)
	}
	u := &unit{
		project: p, Analysis: r.Analysis, root: r, init: &vertex{id: id},
		values:    make(map[semantic.BindingID]ast.Expression),
		functions: make(map[*ast.FunctionLiteral]*function),
		decls:     make(map[*ast.LetStatement]*vertex),
		exports:   make(map[string]ast.Expression),
		reads:     make(map[semantic.BindingID]bool),
	}
	p.public[id] = u.init
	p.units = append(p.units, u)
	u.indexProgram()
	if layout != nil {
		p.namespaces[layout] = u
		return u.linkExports(layout)
	}
	return nil
}

func (u *unit) indexProgram() {
	for _, ref := range u.References {
		if ref.Use != semantic.Write {
			u.reads[ref.Binding] = true
		}
	}
	for _, s := range u.Program.Statements {
		u.indexStatement(s)
	}
}

func (u *unit) indexStatement(s ast.Statement) {
	owner := u.owner(s)
	// Index before adding calls, including forward references in recursive groups.
	ast.Rewrite(s, func(n ast.Node) (ast.Node, bool) {
		switch x := n.(type) {
		case *ast.LetStatement:
			u.values[u.Declarations[x.Name]] = x.Value
		case *ast.MethodStatement:
			u.values[u.Declarations[x.Binding]] = x.Function
		case *ast.FunctionLiteral:
			v := &vertex{id: owner.id}
			if d, ok := s.(*ast.LetStatement); ok && d.Value == x {
				v = owner
			}
			fn := &function{v, u, x}
			u.functions[x] = fn
			u.bodies = append(u.bodies, fn)
		}
		return n, true
	})
}

func (u *unit) owner(s ast.Statement) *vertex {
	d, ok := s.(*ast.LetStatement)
	if !ok || u.RootModuleImports[d] {
		return u.init
	}
	id := ID{u.init.id.Module, d.Name.Value}
	v := &vertex{id: id}
	u.decls[d] = v
	if _, duplicate := u.public[id]; duplicate {
		u.mark(v, Unknown, "ambiguous declaration", d.Span())
	}
	u.public[id] = v
	return v
}

// Use the actual export tuple, not a lookup by spelling: a public field
// can be an alias, an inline closure, or unrelated to a same-named binding.
func (u *unit) linkExports(layout *types.Type) error {
	fields := layout.Fields()
	if len(fields) == 0 {
		return nil
	}
	tuple, err := exportTuple(u.Program.Statements)
	if err != nil {
		return err
	}
	return u.indexExports(tuple, fields)
}

func exportTuple(stmts []ast.Statement) (*ast.TupleLiteral, error) {
	if len(stmts) == 0 {
		return nil, fmt.Errorf("effects: missing module exports")
	}
	last, ok := stmts[len(stmts)-1].(*ast.ExpressionStatement)
	if !ok {
		return nil, fmt.Errorf("effects: missing module export statement")
	}
	tuple, ok := last.Expression.(*ast.TupleLiteral)
	if !ok || !tuple.ModuleExports {
		return nil, fmt.Errorf("effects: invalid export tuple")
	}
	return tuple, nil
}

func (u *unit) indexExports(tuple *ast.TupleLiteral, fields []types.Field) error {
	for _, x := range tuple.Elements {
		if u.isTypeExport(x) {
			continue
		}
		if len(fields) == 0 || !types.Equal(fields[0].Type, u.Types[x]) {
			return fmt.Errorf("effects: invalid export type")
		}
		u.exports[fields[0].Name] = x
		fields = fields[1:]
	}
	if len(fields) != 0 {
		return fmt.Errorf("effects: incomplete export tuple")
	}
	return nil
}

func (u *unit) isTypeExport(x ast.Expression) bool {
	id, ok := x.(*ast.Identifier)
	return ok && u.TypeExports[id]
}
