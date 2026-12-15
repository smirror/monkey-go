package typecheck

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strings"
	"strconv"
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
		return displayVariable(t)
	case types.Quantified:
		return displayQuantified(t, names)
	case types.Struct:
		return displayNominal(t.StructName(), t.Arguments(), names)
	case types.Enum:
		return displayNominal(t.EnumName(), t.Arguments(), names)
	case types.Defined:
		return t.DefinedName()
	case types.Dynamic:
		return "dyn "+t.DynamicContract().Name()
	case types.Function:
		return displayFunction(t, names)
	default:
		return displayComposite(t, names)
	}
}

func displayNominal(name string, args []*types.Type, names map[types.ID]string) string {
	if len(args) == 0 { return name }
	items := make([]string, len(args))
	for i, arg := range args { items[i] = displayType(arg, names) }
	return name + "[" + strings.Join(items, ",") + "]"
}

func displayVariable(t *types.Type) string {
	if name := t.VariableName(); name != "" {
		return name
	}
	return "<unresolved>"
}

func displayFunction(t *types.Type, names map[types.ID]string) string {
	params := t.Parameters()
	rendered := make([]string, len(params))
	for i, param := range params {
		rendered[i] = displayType(param.Type, names)
		if param.ByName {
			rendered[i] = "lazy " + rendered[i]
		}
	}
	return "fn(" + strings.Join(rendered, ",") + ")->" + displayType(t.Arguments()[0], names)
}

func displayComposite(t *types.Type, names map[types.ID]string) string {
	args := t.Arguments()
	if len(args) == 0 {
		return t.String()
	}
	name, _, _ := strings.Cut(t.String(), "<")
	rendered := make([]string, len(args))
	for i, arg := range args {
		rendered[i] = displayType(arg, names)
	}
	return name + "[" + compositeArguments(t, rendered) + "]"
}

func compositeArguments(t *types.Type, rendered []string) string {
	if t.Kind() == types.Tensor {
		if rank, known := t.SequenceRank(); known {
			rendered = append(rendered, strconv.Itoa(rank))
		}
	}
	return strings.Join(rendered, ",")
}

func (c *checker) annotation(node *ast.TypeExpression) *types.Type {
	if node == nil {
		return nil
	}
	var typ *types.Type
	switch node.Form {
	case ast.NamedType:
		typ = c.namedType(node)
	case ast.DynamicType:
		typ = types.DynamicInterface(c.interfaceNamed(node.Constraint))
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
	if node.Qualifier.Literal != "" {
		return c.qualifiedAnnotation(node)
	}
	name := node.Token.Literal
	if typ := c.typeNames[name]; typ != nil {
		if len(node.Arguments) != 0 {
			c.errorAt(node.Span(), "type parameter %s takes no type arguments", name)
		}
		return typ
	}
	if alias, ok := c.genericAliases[name]; ok {
		return c.applyAlias(node, alias)
	}
	if declaration := c.genericTypes[name]; declaration != nil {
		return c.applyNominal(node, declaration, c.annotationArguments(node.Arguments))
	}
	if typ := c.declaredTypes[name]; typ != nil {
		return c.declaredAnnotation(node, typ)
	}
	if c.interfaces[name]!=nil {
		c.errorAt(node.Span(),"interface %s is only a generic constraint",name)
		return nil
	}
	if primitive, ok := types.SourcePrimitive(name); ok {
		return c.primitiveAnnotation(node, primitive)
	}
	if kind, ok := types.SourceConstructor(name); ok {
		return c.constructorAnnotation(node, kind)
	}
	c.errorAt(node.Span(), "unknown or unsupported type: %s", name)
	return nil
}

func (c *checker) qualifiedAnnotation(node *ast.TypeExpression) *types.Type {
	entry, ok := c.moduleType(node)
	if !ok {
		return nil
	}
	if entry.Contract != nil {
		c.errorAt(node.Span(), "interface %s is only a generic constraint", node.String())
		return nil
	}
	if entry.Generic != nil {
		return c.applyNominal(node, entry.Generic, c.annotationArguments(node.Arguments))
	}
	if entry.Alias != nil {
		return c.applyAlias(node, aliasTemplate{params: entry.Alias.Parameters(), target: entry.Alias.Target()})
	}
	return c.declaredAnnotation(node, entry.Closed)
}

func (c *checker) primitiveAnnotation(node *ast.TypeExpression, typ *types.Type) *types.Type {
	if len(node.Arguments) != 0 {
		c.errorAt(node.Span(), "primitive type %s takes no type arguments", node.Token.Literal)
	}
	return typ
}

func (c *checker) constructorAnnotation(node *ast.TypeExpression, kind types.Kind) *types.Type {
	args := c.annotationArguments(node.Arguments)
	typ, err := checkedConstructor(node, kind, args)
	if err != nil {
		c.errorAt(node.Span(), "invalid type arguments for %s", node.Token.Literal)
		return nil
	}
	if !validHashKeys(typ) {
		c.errorAt(node.Span(), "HashMap key type must be hashable")
	}
	return typ
}

func checkedConstructor(node *ast.TypeExpression, kind types.Kind, args []*types.Type) (*types.Type,error) {
	if node.TensorRank == "" { return types.Apply(kind,args...) }
	if kind != types.Tensor || len(args)!=1 {
		return nil, fmt.Errorf("invalid fixed Tensor descriptor")
	}
	rank, err := strconv.ParseUint(node.TensorRank,10,8)
	if err != nil || rank>types.MaxSourceTensorRank {
		return nil,fmt.Errorf("invalid fixed Tensor rank")
	}
	return types.FixedTensor(args[0],int(rank))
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
	return c.quantify(node.TypeParameters, vars, c.monomorphicAnnotation(node))
}

func (c *checker) monomorphicAnnotation(node *ast.TypeExpression) *types.Type {
	params := make([]types.Parameter, len(node.Parameters))
	for i, param := range node.Parameters {
		params[i] = types.Parameter{Type: c.annotation(param.Type), ByName: param.ByName}
	}
	return functionType(params, c.annotation(node.Result))
}
