package editimpact

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
)

// Binding IDs only join tables within this analysis. Never compare their
// numeric values, frame slots or source coordinates across sessions.
type bindings struct {
	unit
	names     map[semantic.BindingID]ID
	ambiguous map[ID]bool
}

func (u unit) indexBindings() bindings {
	b := bindings{u, map[semantic.BindingID]ID{}, map[ID]bool{}}
	seen := idSet{}
	for _, stmt := range u.checked.Analysis.Program.Statements {
		decl, ok := stmt.(*ast.LetStatement)
		if !ok || decl.Name == nil {
			continue
		}
		local := u.checked.Analysis.Declarations[decl.Name]
		id := ID{u.path, decl.Name.Value}
		b.ambiguous[id] = seen[id] || local == 0
		seen[id] = true
		b.names[local] = id
	}
	return b
}

func (b bindings) declaration(decl *ast.LetStatement) (ID, Definition) {
	a := b.checked.Analysis
	local := a.Declarations[decl.Name]
	id := b.names[local]
	typ := a.BindingTypes[local]
	d := Definition{Signature: typ.String(), Body: sourceOf(decl), Unknown: b.ambiguous[id] || typ == nil}
	switch fn := decl.Value.(type) {
	case *ast.FunctionLiteral:
		d.Kind = "function"
		if len(fn.TypeParameters) != 0 || len(b.checked.Quantified[local]) != 0 {
			d.Kind = "specialization"
		}
	default:
		d.Kind = "value"
		if decl.Constant {
			d.Kind = "constant"
		}
	}
	b.references(&d, decl.Value)
	return id, d
}

func (b bindings) initializer(d *Definition, stmt ast.Statement) {
	switch n := stmt.(type) {
	case *ast.LetStatement: // import; direct uses are resolved at member sites
		call, _ := n.Value.(*ast.CallExpression)
		ns := b.checked.Imports[call]
		if ns == nil {
			d.Unknown = true
			return
		}
		d.Uses = append(d.Uses, ID{ns.ModulePath(), "$init"})
	case *ast.ExpressionStatement:
		b.references(d, n.Expression)
	}
}

// Rewrite visits the original checked nodes before copying. Only direct
// namespace selections with a matching exported binding get a precise edge.
func (b bindings) references(d *Definition, expr ast.Expression) {
	ast.Rewrite(expr, func(node ast.Node) (ast.Node, bool) {
		switch n := node.(type) {
		case *ast.FieldExpression:
			if b.member(d, n.Left, n.Name.Literal) {
				return n, false
			}
		case *ast.Identifier:
			b.reference(d, n)
		}
		return node, true
	})
}

func (b bindings) member(d *Definition, receiver ast.Expression, name string) bool {
	typ := b.checked.Analysis.Types[receiver]
	if !typ.IsModuleNamespace() {
		return false
	}
	// Uses is a set for propagation, but the order of resolved receivers
	// matters for e.g. x.f()-y.f() when the import aliases are swapped.
	d.Body += fmt.Sprintf("\x00%q:%q", typ.ModulePath(), name)
	d.Uses = append(d.Uses, ID{typ.ModulePath(), name})
	return true
}

func (b bindings) reference(d *Definition, n *ast.Identifier) {
	a := b.checked.Analysis
	ref, ok := a.References[n]
	if !ok { // parameters and local declarations are not reads
		return
	}
	if id, ok := b.names[ref.Binding]; ok {
		d.Uses = append(d.Uses, id)
		return
	}
	if ref.Access == semantic.GlobalAccess || ref.Binding == 0 {
		d.Unknown = true
	}
}
