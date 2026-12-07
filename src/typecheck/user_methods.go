package typecheck

import (
	"maps"
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

type methodKey struct {
	receiver types.ID
	name string
}

// Methods are declaration-ordered, closed functions. The first parameter
// is an ordinary value binding with its type supplied by the qualifier.
func (c *checker) methodDeclaration(node *ast.MethodStatement) *types.Type {
	return c.methodWithContract(node, nil)
}

func (c *checker) methodWithContract(node *ast.MethodStatement, contract *types.Type) *types.Type {
	layout := c.annotation(node.Receiver)
	if layout.Kind() != types.Struct && layout.Kind() != types.Enum {
		c.errorAt(node.Receiver.Span(),"method receiver requires a declared struct or enum")
		return nil
	}
	fn := node.Function
	if !c.validMethodHeader(node) {
		return nil
	}
	key := methodKey{layout.ID(),node.Name.Literal}
	if c.methods[key] != 0 {
		c.errorAt(node.Name.Span,"duplicate method %s on %s",key.name,Display(layout))
		return nil
	}
	if _,_,exists := layout.FieldIndex(key.name); exists {
		c.errorAt(node.Name.Span,"method %s conflicts with field on %s",key.name,Display(layout))
		return nil
	}
	var expected *types.Type
	if contract != nil {
		params := append([]types.Parameter{{Type: layout}}, contract.Parameters()...)
		expected = functionType(params, contract.Arguments()[0])
		if len(fn.Parameters) != len(params) {
			c.errorAt(node.Span(), "method %s has wrong parameter count", key.name)
			return nil
		}
	}
	shape := c.shape(fn,expected)
	shape.params[0].Type = layout
	id := c.binding(node.Binding)
	// Earlier constraint instantiations retain their declaration-order view.
	c.methods=maps.Clone(c.methods)
	c.methods[key] = id
	c.bind(node.Binding,functionType(shape.params,shape.result))
	typ := c.functionBody(fn,shape)
	typ = c.solver.Resolve(typ)
	if !types.Concrete(typ) {
		c.errorAt(node.Span(),"cannot infer closed method type; provide annotations")
		return nil
	}
	if expected != nil && !types.Equal(typ, expected) {
		c.errorAt(node.Span(), "method %s has %s, expected %s", key.name, Display(typ), Display(expected))
		return nil
	}
	c.bind(node.Binding,typ)
	return types.UnitType
}

func (c *checker) validMethodHeader(node *ast.MethodStatement) bool {
	fn := node.Function
	if len(fn.TypeParameters) != 0 {
		c.errorAt(node.Span(),"generic method declarations are not supported yet")
		return false
	}
	if len(fn.Parameters)==0 || fn.Parameters[0].Value!="self" || fn.Parameters[0].Annotation!=nil {
		c.errorAt(node.Span(),"method requires self or mut self as its first parameter")
		return false
	}
	seen := make(map[string]bool)
	for _, param := range fn.Parameters {
		if param.ByName {
			c.errorAt(param.Span(),"method parameters must be eager")
			return false
		}
		if seen[param.Value] {
			c.errorAt(param.Span(),"duplicate method parameter %s",param.Value)
			return false
		}
		seen[param.Value]=true
	}
	return true
}

func (c *checker) userMethodCall(node *ast.CallExpression, field *ast.FieldExpression, id semantic.BindingID, ret *returns) *types.Type {
	fn := c.solver.Resolve(c.bindings[id])
	if fn.Kind()!=types.Function {
		c.errorAt(field.Span(),"method has no checked callable signature")
		return nil
	}
	params := fn.Parameters()
	if len(params)==0 {
		c.errorAt(field.Span(),"method has no receiver")
		return nil
	}
	bound := functionType(params[1:],fn.Arguments()[0])
	c.note(field,bound)
	c.result.Analysis.MethodCalls[node] = id
	return c.callFunction(node,bound,ret)
}

// A declared method name may be known before the receiver type is known.
// Preserve the existing restriction for colliding lazy callable fields.
func (c *checker) eagerMemberArguments(node *ast.CallExpression) bool {
	for _, arg := range c.result.Analysis.Calls[node].Arguments {
		if arg.Mode==semantic.Eager {
			return true
		}
	}
	return false
}
