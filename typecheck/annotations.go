package typecheck

import (
	"fmt"
	"maps"
	"monkey-go/ast"
	"monkey-go/types"
	"strings"
)

// Display uses source notation rather than internal structural ID encoding.
func Display(t *types.Type) string {
	return displayType(t, nil)
}

func displayType(t *types.Type, names map[types.ID]string) string {
	switch t.Kind() {
	case types.Invalid:
		return "[invalid]"
	case types.Variable:
		if name := names[t.ID()]; name != "" {
			return name
		}
		if name := t.VariableName(); name != "" {
			return name
		}
	case types.Quantified:
		return displayQuantified(t, names)
	case types.Function:
		params := t.Parameters()
		rendered := make([]string, len(params))
		for i, param := range params {
			rendered[i] = displayType(param.Type, names)
			if param.ByName {
				rendered[i] = "lazy " + rendered[i]
			}
		}
		return "fn(" + strings.Join(rendered, ",") + ")->" + displayType(t.Arguments()[0], names)
	default:
		if args := t.Arguments(); len(args) != 0 {
			name, _, _ := strings.Cut(t.String(), "<")
			rendered := make([]string, len(args))
			for i, arg := range args {
				rendered[i] = displayType(arg, names)
			}
			return name + "[" + strings.Join(rendered, ",") + "]"
		}
	}
	return t.String()
}

var primitiveTypes = map[string]*types.Type{
	"i64": types.I64, "f64": types.F64, "Bool": types.Bool,
	"String": types.Text, "Unit": types.UnitType, "None": types.NoneType,
	"Never": types.NeverType, "Range": types.IntRange,
}

var constructors = map[string]types.Kind{
	"Array": types.Array, "HashMap": types.HashMap,
	"Option": types.Option, "Result": types.Result,
}

func (c *checker) annotation(node *ast.TypeExpression) *types.Type {
	if node == nil {
		return nil
	}
	var typ *types.Type
	switch node.Form {
	case ast.NamedType:
		typ = c.namedType(node)
	case ast.GroupedType:
		typ = types.UnitType
		if len(node.Arguments) == 1 {
			typ = c.annotation(node.Arguments[0])
		}
	case ast.UnionType:
		typ = c.join(c.annotationArguments(node.Arguments)...)
	case ast.FunctionType:
		typ = c.functionAnnotation(node)
	default:
		c.errorAt(node.Span(), "unsupported type syntax")
	}
	return c.note(node, typ)
}

func (c *checker) annotationArguments(nodes []*ast.TypeExpression) []*types.Type {
	args := make([]*types.Type, len(nodes))
	for i, node := range nodes {
		args[i] = c.annotation(node)
	}
	return args
}

func (c *checker) namedType(node *ast.TypeExpression) *types.Type {
	name := node.Token.Literal
	if typ := c.typeNames[name]; typ != nil {
		if len(node.Arguments) != 0 {
			c.errorAt(node.Span(), "type parameter %s takes no type arguments", name)
		}
		return typ
	}
	if primitive, ok := primitiveTypes[name]; ok {
		return c.primitiveAnnotation(node, primitive)
	}
	if kind, ok := constructors[name]; ok {
		return c.constructorAnnotation(node, kind)
	}
	c.errorAt(node.Span(), "unknown or unsupported type: %s", name)
	return nil
}

func (c *checker) primitiveAnnotation(node *ast.TypeExpression, typ *types.Type) *types.Type {
	if len(node.Arguments) != 0 {
		c.errorAt(node.Span(), "primitive type %s takes no type arguments", node.Token.Literal)
	}
	return typ
}

func (c *checker) constructorAnnotation(node *ast.TypeExpression, kind types.Kind) *types.Type {
	args := c.annotationArguments(node.Arguments)
	typ, err := types.Apply(kind, args...)
	if err != nil {
		c.errorAt(node.Span(), "invalid type arguments for %s", node.Token.Literal)
		return nil
	}
	if !validHashKeys(typ) {
		c.errorAt(node.Span(), "HashMap key type must be hashable")
	}
	return typ
}

func (c *checker) functionAnnotation(node *ast.TypeExpression) *types.Type {
	if len(node.TypeParameters) == 0 {
		return c.monomorphicAnnotation(node)
	}
	restore := c.enterTypeParameterScope()
	defer restore()
	vars := c.declareTypeParameters(node.TypeParameters)
	if len(vars) != len(node.TypeParameters) {
		return nil
	}
	body := c.monomorphicAnnotation(node)
	return c.quantify(node.TypeParameters, vars, body)
}

func (c *checker) monomorphicAnnotation(node *ast.TypeExpression) *types.Type {
	params := make([]types.Parameter, len(node.Parameters))
	for i, param := range node.Parameters {
		params[i] = types.Parameter{Type: c.annotation(param.Type), ByName: param.ByName}
	}
	return functionType(params, c.annotation(node.Result))
}


func displayQuantified(typ *types.Type, outer map[types.ID]string) string {
	names := maps.Clone(outer)
	if names == nil {
		names = make(map[types.ID]string)
	}
	used := make(map[string]bool)
	for _, name := range names {
		used[name] = true
	}
	bound := typ.BoundVariables()
	rendered := make([]string, len(bound))
	for i, variable := range bound {
		name := variable.VariableName()
		if name == "" {
			name = fmt.Sprintf("T%d", i+1)
		}
		for used[name] {
			name += "_"
		}
		used[name] = true
		names[variable.ID()] = name
		rendered[i] = name
	}
	return "fn[" + strings.Join(rendered, ",") + "]" +
		strings.TrimPrefix(displayType(typ.Arguments()[0], names), "fn")
}
