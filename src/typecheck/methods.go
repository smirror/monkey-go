package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/methods"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (c *checker) memberCall(node *ast.CallExpression, field *ast.FieldExpression, expected *types.Type, ret *returns) *types.Type {
	if qualifier,chosen:=c.moduleEnumQualifier(field);chosen {
		if qualifier==nil {return nil}
		c.result.CallModes[node]=make([]semantic.ArgumentMode,len(node.Arguments))
		return c.enumMemberForType(field,qualifier,node.Arguments,expected,ret)
	}
	if c.result.Analysis.TypeMembers[field] {
		c.result.CallModes[node] = make([]semantic.ArgumentMode, len(node.Arguments))
		if c.scalarMemberError(field,true) { return nil }
		if ast.IsTaggedQualifier(field) { return c.taggedMember(field,node.Arguments,expected,ret) }
		return c.enumMember(field, node.Arguments, expected, ret)
	}
	op, intrinsic := methods.Operation(field.Name.Literal)
	var hint *types.Type
	if _, literal := field.Left.(*ast.ArrayLiteral); literal {
		hint = methodReceiverHint(op, expected)
	}
	receiver := c.expression(field.Left, hint, ret)
	if receiver.Kind() == types.Never {
		return receiver
	}
	if receiver == nil {
		return nil
	}
	if receiver.Constraint()!=nil && c.solver.IsRigid(receiver.ID()) {
		return c.constrainedMethodCall(node,field,receiver.Constraint(),ret)
	}
	key:=methodKey{receiver.ID(),field.Name.Literal}
	if id := c.methods[key]; id != 0 {
		return c.userMethodCall(node,field,id,ret)
	}
	if method,ok:=findImportedMethod(c.moduleImports,key);ok {
		c.result.Analysis.ImportedMethodCalls[node]=method
		c.note(field,method.Signature)
		return c.callFunction(node,method.Signature,ret)
	}
	if receiver.Kind() == types.Struct {
		return c.recordMemberCall(node, field, receiver, intrinsic || c.eagerMemberArguments(node), ret)
	}
	if receiver.Kind() == types.Enum {
		c.errorAt(field.Name.Span,"unknown method %s on %s",field.Name.Literal,Display(receiver))
		return nil
	}
	if !intrinsic {
		c.errorAt(field.Name.Span, "unknown method %s on %s", field.Name.Literal, Display(receiver))
		return nil
	}
	return c.intrinsicMethodCall(node, field, op, receiver, expected, ret)
}

// toMatrix retains contextual element typing for a newly constructed Array
// receiver. No other method changes the type of a pre-existing receiver.
func methodReceiverHint(op string, expected *types.Type) *types.Type {
	if op == "to_matrix" {
		wanted := typeArgument(typeArgument(expected, types.Result, 0), types.Matrix, 0)
		if wanted != nil {
			return construct(types.Array, construct(types.Array, wanted))
		}
	}
	return nil
}

func (c *checker) recordMemberCall(node *ast.CallExpression, field *ast.FieldExpression, receiver *types.Type, intrinsicName bool, ret *returns) *types.Type {
	_, fn, present := receiver.FieldIndex(field.Name.Literal)
	if !present {
		c.errorAt(field.Name.Span, "unknown field %s on %s", field.Name.Literal, Display(receiver))
		return nil
	}
	if intrinsicName {
		// Lexical resolution treats registered method names as eager. A
		// same-named lazy callable field must be read into a binding first.
		params := fn
		if fn.Kind() == types.Quantified {
			params = fn.Arguments()[0] // inspect modes without instantiating type arguments
		}
		if params.Kind() == types.Function {
			for _, param := range params.Parameters() {
				if param.ByName {
					c.errorAt(field.Name.Span, "read lazy callable field into a binding before calling it")
					return nil
				}
			}
		}
	}
	c.note(field, fn)
	return c.callFunction(node, fn, ret)
}

func (c *checker) intrinsicMethodCall(node *ast.CallExpression, field *ast.FieldExpression, op string, receiver, expected *types.Type, ret *returns) *types.Type {
	// Reuse the existing builtin typing rules with the receiver in slot 0.
	// This synthetic call is never evaluated or added to the checked AST;
	// real call metadata has exactly the source-level argument count.
	synthetic := *node
	synthetic.Arguments = append([]ast.Expression{field.Left}, node.Arguments...)
	rule, ok := builtinArities[op]
	if !ok {
		c.errorAt(field.Name.Span, "unimplemented method %s", field.Name.Literal)
		return nil
	}
	if !c.arity(&synthetic, rule.min, rule.max) {
		return nil
	}
	args := make([]*types.Type, len(synthetic.Arguments))
	args[0] = receiver
	call := &builtinInvocation{name: op, node: &synthetic, expected: expected, ret: ret, args: args, receiverChecked: true}
	result := c.checkBuiltin(call)
	params := make([]types.Parameter, len(node.Arguments))
	for i := range params {
		params[i].Type = c.solver.Resolve(call.args[i+1])
	}
	c.note(field, functionType(params, result))
	c.result.CallModes[node] = make([]semantic.ArgumentMode, len(params))
	return result
}
