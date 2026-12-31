package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/builtin"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

// Unchecked execution can resolve bare primitive type names, but not
// static alias/module type exports. Visible values retain normal dispatch.
func uncheckedNumericParse(field *ast.FieldExpression, env *object.Environment) *types.Type {
	if field.Name.Literal != "parse" {
		return nil
	}
	name, args := ast.MemberTypeQualifier(field)
	if name == nil || len(args) != 0 || visibleValue(name, env) {
		return nil
	}
	target, _ := types.SourcePrimitive(name.Value)
	if !types.RuntimeNumeric(target) {
		return nil
	}
	return target
}
func (node callSite) evalNumericParse(target *types.Type, env *object.Environment) object.Object {
	args := node.Arguments
	if len(args) != 1 {
		return newError("numeric parse requires exactly one argument")
	}
	value := eval(args[0], env)
	if isEvaluationExit(value) {
		return value
	}
	return node.intrinsic(func() object.Object { return builtin.ParseNumeric(target, value) })
}
