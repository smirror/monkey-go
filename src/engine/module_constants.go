package engine

import (
	"monkey-go/src/ast"
	"monkey-go/src/typecheck"
	"monkey-go/src/types"
)

type associatedConstantKey struct {
	owner types.ID
	name  string
}

func (g *moduleGraph) dependencies(importer modulePath) typecheck.ModuleDependencies {
	resolve := g.importer(importer)
	if g.edit != nil {
		resolve = g.edit.recordImports(importer, resolve)
	}
	return typecheck.ModuleDependencies{Import: resolve, AssociatedConstant: g.associatedConstant}
}

func (g *moduleGraph) associatedConstant(owner types.ID, name string) ast.Expression {
	key := associatedConstantKey{owner, name}
	for _, plan := range g.plans {
		if value := plan.constants[key]; value != nil {
			return ast.Modify(value, func(node ast.Node) ast.Node { return node }).(ast.Expression)
		}
	}
	return nil
}

// Publish only constants whose nominal owners and member names are public
// in this checked namespace. Re-exports retain the same original snapshot.
func (g *moduleGraph) moduleConstants(state *typecheck.State, layout *types.Type) map[associatedConstantKey]ast.Expression {
	out := make(map[associatedConstantKey]ast.Expression)
	for _, member := range layout.PublicModuleMembers().Associated {
		value := state.AssociatedConstantSnapshot(member.Owner, member.Name)
		if value == nil {
			value = g.associatedConstant(member.Owner, member.Name)
		}
		if value != nil {
			out[associatedConstantKey{member.Owner, member.Name}] = value
		}
	}
	return out
}
