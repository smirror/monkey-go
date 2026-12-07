package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) fixedQualifier(field *ast.FieldExpression) *types.Type {
	identifier, ok := field.Left.(*ast.Identifier)
	if !ok { return nil }
	name:=identifier.Value
	typ:=c.declaredTypes[name]
	if typ==nil {
		typ,_=types.SourcePrimitive(name)
	}
	if types.FixedNumeric(typ) {
		return typ
	}
	return nil
}

func (c *checker) fixedConversion(node *ast.CallExpression,field *ast.FieldExpression,target *types.Type,ret *returns) *types.Type {
	if field.Name.Literal!="from" {
		c.errorAt(field.Name.Span,"unknown type member %s on %s",field.Name.Literal,Display(target))
		return nil
	}
	if !c.arity(node,1,1) {
		return nil
	}
	actual:=c.expression(node.Arguments[0],wideLiteralHint(node.Arguments[0]),ret)
	c.note(field,target)
	if actual.Kind()==types.Never {
		return actual
	}
	if !types.ExplicitConversion(c.solver.Resolve(actual),target) {
		c.errorAt(node.Span(),"cannot convert %s to %s",Display(actual),Display(target))
		return nil
	}
	return target
}
