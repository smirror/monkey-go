package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/methods"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

func (c *checker) memberCall(node *ast.CallExpression, field *ast.FieldExpression, expected *types.Type, ret *returns) *types.Type {
	if qualifier,chosen:=c.typeMemberQualifier(field);chosen {
		if qualifier==nil{return nil}
		c.result.CallModes[node]=make([]semantic.ArgumentMode,len(node.Arguments))
		return c.typeMemberCall(node,field,qualifier,expected,ret)
	}
	op, intrinsic := methods.Operation(field.Name.Literal)
	var hint *types.Type
	if _, literal := field.Left.(*ast.ArrayLiteral); literal {
		hint = methodReceiverHint(op, expected)
	}
	receiver := c.expression(field.Left, hint, ret)
	c.needShape(receiver)
	if receiver.Kind() == types.Never {
		return c.unreachableCall(node, ret)
	}
	if receiver == nil {
		return nil
	}
	if contract := c.methodContract(receiver); contract != nil {
		return c.constrainedMethodCall(node, field, receiver, contract, ret)
	}
	if id,method:=c.lookupMethod(receiver,field.Name.Literal);id!=0||method.Signature!=nil{
		if id!=0{return c.userMethodCall(node,field,receiver,id,nil,ret)}
		return c.importedMethodCall(node,field,receiver,method,nil,ret)
	}
	if receiver.Kind() == types.Struct {
		return c.recordMemberCall(node, field, receiver, ret)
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

func (c *checker) recordMemberCall(node *ast.CallExpression, field *ast.FieldExpression, receiver *types.Type, ret *returns) *types.Type {
	if receiver.IsModuleNamespace(){
		if entry,ok:=receiver.ExportedType(field.Name.Literal);ok{
			return c.moduleTypeConversion(node,field,entry,ret)
		}
	}
	_, fn, present := receiver.FieldIndex(field.Name.Literal)
	if !present {
		c.errorAt(field.Name.Span, "unknown field %s on %s", field.Name.Literal, Display(receiver))
		return nil
	}
	c.note(field, fn)
	return c.callFunction(node, fn, ret)
}

// Contract observations cannot dispatch to a user-defined method of the same name.
func (c *checker) contractCall(node *ast.CallExpression, expected *types.Type, ret *returns) *types.Type {
	field := ast.ContractObservation(node)
	if field == nil || c.result.Analysis.TypeMembers[field] {
		c.errorAt(node.Span(), "contract calls require an Option, Array or Tuple value, not a type")
		return nil
	}
	receiver := c.expression(field.Left, nil, ret)
	if message := contractReceiverError(field.Name.Literal, receiver.Kind()); message != "" {
		c.errorAt(field.Left.Span(), "%s", message)
		return nil
	}
	op, _ := methods.Operation(field.Name.Literal)
	return c.intrinsicMethodCall(node, field, op, receiver, expected, ret)
}

// The verifier models Array length and Tuple arity, not byte-string
// decoding, map cardinality or user-defined methods named len.
func contractReceiverError(name string, kind types.Kind) string {
	if name == "len" {
		if kind != types.Array && kind != types.Tuple {
			return "contract len() requires an Array or Tuple parameter or result"
		}
	} else if kind != types.Option && kind != types.None {
		return "contract calls require an Option value"
	}
	return ""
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
	before := len(c.result.Diagnostics)
	result := c.checkBuiltin(call)
	if len(c.result.Diagnostics) != before {
		c.needElements(receiver)
	}
	params := make([]types.Parameter, len(node.Arguments))
	for i := range params {
		params[i].Type = c.solver.Resolve(call.args[i+1])
	}
	c.note(field, functionType(params, result))
	if methods.TypedSequence(op){c.result.callSignatures[node]=functionType(append([]types.Parameter{{Type:receiver}},params...),result)}
	c.result.CallModes[node] = make([]semantic.ArgumentMode, len(params))
	return result
}
