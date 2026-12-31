package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

const maxSpecializationsPerClosure = 1024

// Generate a concrete executable body once for each checked signature and
// originating closure. Captured cells, including the recursive self cell,
// remain those of the original closure. A specialization is not a fresh
// user-visible function identity.
func specializeCallable(value object.Object, instance, owner *types.Type) object.Object {
	fn, ok := value.(*object.Function)
	if !ok || fn.Signature.Kind() != types.Quantified {
		return value
	}
	if !selectedInstance(instance, owner) {
		return value
	}
	key := types.SpecializationKey(instance, owner)
	if ready := fn.Specializations[key]; ready != nil {
		return ready
	}
	sub, err := types.BindMemberSpecialization(fn.Signature, instance, owner)
	if err != nil {
		return newError("%s", err.Error())
	}
	if len(fn.Specializations) >= maxSpecializationsPerClosure {
		return newError("generic specialization limit exceeded")
	}
	body := specializeBody(fn.Body, sub)
	origin := fn
	if fn.GenericOrigin != nil {
		origin = fn.GenericOrigin
	}
	ready := &object.Function{Parameters: fn.Parameters, Body: body, Env: fn.Env, Signature: instance, GenericOrigin: origin}
	if fn.Specializations == nil {
		fn.Specializations = make(map[types.ID]*object.Function)
	}
	fn.Specializations[key] = ready
	return ready
}
func selectedInstance(instance, owner *types.Type) bool {
	if instance == nil {
		return false
	}
	return instance.Kind() != types.Quantified || owner != nil
}

func specializeBody(body *ast.BlockStatement, sub map[types.ID]*types.Type) *ast.BlockStatement {
	return ast.Modify(body, func(n ast.Node) ast.Node {
		switch v := n.(type) {
		case *ast.FunctionLiteral:
			v.CheckedSignature = types.Substitute(v.CheckedSignature, sub)
		case *ast.CallExpression:
			v.CheckedSignature = types.Substitute(v.CheckedSignature, sub)
			v.ConversionTarget = types.Substitute(v.ConversionTarget, sub)
			v.NumericParseTarget = types.Substitute(v.NumericParseTarget, sub)
			v.TensorNarrowTarget = types.Substitute(v.TensorNarrowTarget, sub)
		case *ast.FieldExpression:
			v.NumericParseTarget = types.Substitute(v.NumericParseTarget, sub)
		case *ast.SpecializedExpression:
			v.Signature = types.Substitute(v.Signature, sub)
			v.Owner = types.Substitute(v.Owner, sub)
		default:
			specializeLayout(n, sub)
		}
		return n
	}).(*ast.BlockStatement)
}

func specializeLayout(node ast.Node, sub map[types.ID]*types.Type) {
	switch v := node.(type) {
	case *ast.DynamicExpression:
		v.Source = types.Substitute(v.Source, sub)
	case *ast.RecordLiteral:
		v.Layout = types.Substitute(v.Layout, sub)
	case *ast.EnumLiteral:
		v.Layout = types.Substitute(v.Layout, sub)
	case *ast.Pattern:
		v.EnumLayout = types.Substitute(v.EnumLayout, sub)
		v.StructLayout = types.Substitute(v.StructLayout, sub)
	}
}
