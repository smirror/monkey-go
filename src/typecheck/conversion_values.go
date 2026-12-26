package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/semantic"
	"monkey-go/src/types"
)

// PreludeConversion returns the destination of a direct call to a standard
// conversion function. Resolve by binding, not spelling: a local int or
// string is an ordinary callable, as are conversions passed as values.
func (r *Result) PreludeConversion(call *ast.CallExpression) *types.Type {
	name, ok := call.Function.(*ast.Identifier)
	if !ok {
		return nil
	}
	binding := r.Analysis.Bindings[r.Analysis.References[name].Binding]
	if binding.Kind != semantic.BuiltinBinding {
		return nil
	}
	return conversionTarget(binding.Symbol.Name)
}

// Builtin conversions are overloaded operations, not unconditionally
// polymorphic values. Resolve one concrete eager callable signature
// from the expected input, using the same rules as a direct conversion.
func (c *checker) conversionValue(node *ast.Identifier, expected *types.Type) (*types.Type, bool) {
	target:=conversionTarget(c.builtinName(node))
	if target==nil || expected.Kind()!=types.Function {
		return nil,false
	}
	params:=expected.Parameters()
	if len(params)!=1 || params[0].ByName {
		c.errorAt(node.Span(),"conversion %s requires a unary eager callable type",node.Value)
		return nil,true
	}
	input:=c.solver.Resolve(params[0].Type)
	if !types.ExplicitConversion(input,target) {
		c.errorAt(node.Span(),"cannot convert %s to %s",Display(input),Display(target))
		return nil,true
	}
	return functionType([]types.Parameter{{Type:input}},target),true
}

func callbackContext(input []*types.Type,wanted *types.Type)*types.Type{
	params:=make([]types.Parameter,len(input))
	for i,t:=range input{params[i].Type=t}
	if wanted==nil{wanted=types.FreshVariable()}
	return functionType(params,wanted)
}
