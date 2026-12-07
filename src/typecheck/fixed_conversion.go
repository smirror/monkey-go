package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

// Scalar type calls share the existing checked conversion semantics.
func (c *checker) typeConversion(node *ast.CallExpression, ret *returns) *types.Type {
	name:=node.Function.(*ast.Identifier)
	target:=c.declaredTypes[name.Value]
	if target==nil {target,_=types.SourcePrimitive(name.Value)}
	if !types.ScalarConversionTarget(target) {
		c.errorAt(name.Span(),"type %s is not a scalar conversion target",name.Value)
		return nil
	}
	return c.convertScalar(node,name,target,ret)
}

func (c *checker) convertScalar(node *ast.CallExpression, callee ast.Expression, target *types.Type, ret *returns) *types.Type {
	if !c.arity(node,1,1) {return nil}
	actual:=c.expression(node.Arguments[0],wideLiteralHint(node.Arguments[0]),ret)
	c.note(callee,target)
	if actual.Kind()==types.Never {return actual}
	if !types.ExplicitConversion(c.solver.Resolve(actual),target) {
		c.errorAt(node.Span(),"cannot convert %s to %s",Display(actual),Display(target))
		return nil
	}
	return target
}
