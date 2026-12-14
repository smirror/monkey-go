package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// AssociatedConstantSnapshot returns a private copy of a locally folded
// declaration. The engine publishes only members of the accepted namespace.
func (s *State) AssociatedConstantSnapshot(owner types.ID,name string) ast.Expression {
	value:=s.constants[s.associated[methodKey{owner,name}]]
	if value==nil {return nil}
	return ast.Modify(value,func(node ast.Node)ast.Node{return node}).(ast.Expression)
}

func (c *checker) localConstantOwner(name string) types.ID {
	if family:=c.genericTypes[name];family!=nil {return family.ID()}
	if layout:=c.declaredTypes[name];layout!=nil {return layout.NominalIdentity()}
	if alias:=c.genericAliases[name];alias.target!=nil {return alias.target.NominalIdentity()}
	return ""
}

func (c *checker) qualifiedConstantCandidate(name *ast.Identifier,qualifier *ast.TypeExpression,member string)ast.Expression {
	id:=c.result.Analysis.References[name].Binding
	binding:=c.result.Analysis.Bindings[id]
	if binding.Mutable||binding.ByName {return nil}
	namespace:=c.solver.Resolve(c.bindings[id])
	entry,ok:=namespace.ExportedType(qualifier.Token.Literal)
	if !ok {return nil}
	return c.publicConstant(namespace,constantExportOwner(entry),member)
}

func constantExportOwner(entry types.ExportedType)types.ID{
	if entry.Generic!=nil {return entry.Generic.ID()}
	if entry.Closed!=nil {return entry.Closed.NominalIdentity()}
	if entry.Alias!=nil {return entry.Alias.Target().NominalIdentity()}
	return ""
}

func (c *checker) publicConstant(namespace *types.Type,owner types.ID,name string)ast.Expression{
	if owner==""||c.importedConstant==nil {return nil}
	for _,member:=range namespace.PublicModuleMembers().Associated{
		if member.Owner==owner&&member.Name==name {
			return c.importedConstant(owner,name)
		}
	}
	return nil
}
