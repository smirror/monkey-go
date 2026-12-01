package semantic

import (
	"monkey-go/ast"
	"monkey-go/types"
)

func (c *checker) annotation(node *ast.TypeExpression) *types.Type {
	if node == nil {
		return nil
	}
	var result *types.Type
	switch node.Form {
	case ast.NamedType:
		result = c.namedType(node)
	case ast.GroupedType:
		if len(node.Arguments) == 0 {
			result = types.UnitType
		} else {
			result = c.annotation(node.Arguments[0])
		}
	case ast.UnionType:
		result = joinTypes(c.typeArguments(node.Arguments)...)
	case ast.FunctionType:
		params := make([]types.Parameter, len(node.Parameters))
		for i, param := range node.Parameters {
			params[i] = types.Parameter{Type: c.annotation(param.Type), ByName: param.ByName}
		}
		result, _ = types.Callable(params, c.annotation(node.Result))
	default:
		result = c.error(node, "unknown type expression")
	}
	c.result.Types[node] = result
	return result
}

func (c *checker) typeArguments(nodes []*ast.TypeExpression) []*types.Type {
	args := make([]*types.Type, len(nodes))
	for i, node := range nodes {
		args[i] = c.annotation(node)
	}
	return args
}

var primitiveTypes = map[string]*types.Type{
	"i64": types.I64, "f64": types.F64, "Bool": types.Bool, "String": types.Text,
	"Unit": types.UnitType, "None": types.NoneType, "Never": types.NeverType, "Range": types.IntRange,
}

var typeConstructors = map[string]types.Kind{
	"Array": types.Array, "HashMap": types.HashMap, "Option": types.Option, "Result": types.Result,
}

func (c *checker) namedType(node *ast.TypeExpression) *types.Type {
	name := node.Token.Literal
	args := c.typeArguments(node.Arguments)
	if primitive := primitiveTypes[name]; primitive != nil {
		if len(args) != 0 {
			return c.error(node, "%s does not take type arguments", name)
		}
		return primitive
	}
	kind, ok := typeConstructors[name]
	if !ok {
		return c.error(node, "unknown or unsupported type %s", name)
	}
	want := 1
	if kind == types.HashMap || kind == types.Result {
		want = 2
	}
	if len(args) != want {
		return c.error(node, "%s expects %d type arguments, got %d", name, want, len(args))
	}
	for _, arg := range args {
		if arg == nil {
			return nil
		}
	}
	if kind == types.HashMap && !hashableType(args[0]) {
		return c.error(node.Arguments[0], "HashMap key type is not hashable: %s", types.SourceString(args[0]))
	}
	return applyType(kind, args...)
}
