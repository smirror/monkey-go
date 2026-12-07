package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// ExportedType exposes a declaration from an accepted type snapshot. It
// preserves nominal identity and generic family identity, not just spelling.
func (s *State) ExportedType(name string) (types.ExportedType,bool) {
	return exportedType(s.declaredTypes[name],s.genericTypes[name])
}

func (c *checker) exportedType(name string) (types.ExportedType,bool) {
	return exportedType(c.declaredTypes[name],c.genericTypes[name])
}

func exportedType(closed *types.Type,generic *types.Nominal) (types.ExportedType,bool) {
	return types.ExportedType{Closed:closed,Generic:generic},closed!=nil || generic!=nil
}

func (c *checker) moduleType(node *ast.TypeExpression) (types.ExportedType,bool) {
	id:=c.result.Analysis.TypeQualifiers[node]
	namespace:=c.solver.Resolve(c.bindings[id])
	return c.namespaceType(namespace,node)
}

func (c *checker) namespaceType(namespace *types.Type,node *ast.TypeExpression) (types.ExportedType,bool) {
	if !namespace.IsModuleNamespace() {
		c.errorAt(node.Span(),"type qualifier %s is not a module namespace",node.Qualifier.Literal)
		return types.ExportedType{},false
	}
	entry,ok:=namespace.ExportedType(node.Token.Literal)
	if !ok {
		c.errorAt(node.Span(),"module %s has no exported type %s",node.Qualifier.Literal,node.Token.Literal)
	}
	return entry,ok
}

// Runtime namespaces contain only values. Erase synthetic type-export
// positions without evaluating them or making type names first-class.
func (l interpreterLowering) moduleExportTuple(node *ast.TupleLiteral) ast.Expression {
	out:=*node
	out.ModuleExports=false
	out.Elements=nil
	for _,element:=range node.Elements {
		if id,ok:=element.(*ast.Identifier);ok && l.result.Analysis.TypeExports[id] {continue}
		out.Elements=append(out.Elements,element)
	}
	if len(out.Elements)==0 {
		unit:=&ast.UnitLiteral{Token:node.Token}
		ast.SetSpan(unit,node.Span())
		return unit
	}
	return &out
}
