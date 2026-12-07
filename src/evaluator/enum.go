package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/types"
)

func evalEnumLiteral(node *ast.EnumLiteral, env *object.Environment) object.Object {
	if node.Layout.Kind() != types.Enum {
		return newError("enum construction requires static checking")
	}
	_, payload, ok := node.Layout.VariantIndex(node.Variant.Literal)
	if !ok || len(payload) != len(node.Elements) {
		return newError("invalid checked enum variant")
	}
	values := evalExpressions(node.Elements, env)
	if len(values) == 1 && isEvaluationExit(values[0]) {
		return values[0]
	}
	value, ok := object.NewEnum(node.Layout, node.Variant.Literal, values)
	if !ok {
		return newError("invalid checked enum payload")
	}
	return value
}

func matchEnum(pattern *ast.Pattern, value object.Object, env *object.Environment) (bool, object.Object) {
	if pattern.EnumLayout.Kind() != types.Enum {
		return false, newError("enum patterns require static checking")
	}
	enum, ok := value.(*object.Enum)
	if !ok {
		return false, nil
	}
	payload, matches := enum.Match(pattern.EnumLayout, pattern.Variant.Literal)
	if !matches || len(payload) != len(pattern.Elements) {
		return false, nil
	}
	for i, element := range pattern.Elements {
		matched, failure := matchValue(element, payload[i], env)
		if !matched || failure != nil {
			return matched, failure
		}
	}
	return true, nil
}
