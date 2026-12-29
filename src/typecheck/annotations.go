package typecheck

import (
	"fmt"
	"monkey-go/src/ast"
	"monkey-go/src/types"
	"strings"
	"strconv"
)

type typeRenderer struct {
	names  map[types.ID]string
	source bool
}

// Display preserves the established notation in diagnostics.
func Display(t *types.Type) string {
	return typeRenderer{}.render(t)
}

// SourceType renders unions in annotation syntax for editors and module signatures.
func SourceType(t *types.Type) string {
	return typeRenderer{source: true}.render(t)
}

func (r typeRenderer) render(t *types.Type) string {
	switch t.Kind() {
	case types.Invalid:
		return "[invalid]"
	case types.Variable:
		if name := r.names[t.ID()]; name != "" {
			return name
		}
		return displayVariable(t)
	case types.Quantified:
		return r.quantified(t)
	case types.Struct:
		return r.nominal(t.StructName(), t.Arguments())
	case types.Enum:
		return r.nominal(t.EnumName(), t.Arguments())
	case types.Defined:
		return t.DefinedName()
	case types.Dynamic:
		return t.DynamicContract().DynamicName()
	case types.Function:
		return r.function(t)
	default:
		return r.composite(t)
	}
}

func (r typeRenderer) nominal(name string, args []*types.Type) string {
	if len(args) == 0 { return name }
	items := make([]string, len(args))
	for i, arg := range args { items[i] = r.render(arg) }
	return name + "<" + strings.Join(items, ",") + ">"
}

func displayVariable(t *types.Type) string {
	if name := t.VariableName(); name != "" {
		return name
	}
	return "<unresolved>"
}

func (r typeRenderer) function(t *types.Type) string {
	params := t.Parameters()
	rendered := make([]string, len(params))
	for i, param := range params {
		rendered[i] = r.render(param.Type)
		if param.ByName {
			rendered[i] = "lazy " + rendered[i]
		}
	}
	return "fn(" + strings.Join(rendered, ",") + ")->" + r.render(t.Arguments()[0])
}

func (r typeRenderer) composite(t *types.Type) string {
	args := t.Arguments()
	if len(args) == 0 {
		return t.String()
	}
	union := r.source && t.Kind() == types.Union
	rendered := make([]string, len(args))
	for i, arg := range args {
		rendered[i] = r.render(arg)
		callable := arg.Kind() == types.Function || arg.Kind() == types.Quantified
		if union && callable {
			rendered[i] = "(" + rendered[i] + ")"
		}
	}
	if union {
		return strings.Join(rendered, " | ")
	}
	name, _, _ := strings.Cut(t.String(), "<")
	return name + "<" + compositeArguments(t, rendered) + ">"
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
	return c.note(node, c.resolveAnnotation(node))
}

func (c *checker) resolveAnnotation(node *ast.TypeExpression) *types.Type {
	switch node.Form {
	case ast.NaturalLiteral:
		c.errorAt(node.Span(), "natural literal %s is not a type", node.String())
	case ast.NamedType:
		return c.namedType(node)
	case ast.DynamicType:
		return types.DynamicInterface(c.resolveConstraint(node.Constraint, types.IntersectDynamicInterfaces))
	case ast.GroupedType:
		if len(node.Arguments) != 1 {
			c.errorAt(node.Span(), "expected one type inside parentheses")
			return nil
		}
		return c.annotation(node.Arguments[0])
	case ast.UnionType:
		return c.join(c.annotationArguments(node.Arguments)...)
	case ast.FunctionType:
		return c.functionAnnotation(node)
	default:
		c.errorAt(node.Span(), "unsupported type syntax")
	}
	return nil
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
		return c.parameterAnnotation(node, typ)
	}
	if declaration := c.genericTypes[name]; declaration != nil {
		return c.nominalAnnotation(node, declaration)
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

func (c *checker) parameterAnnotation(node *ast.TypeExpression, param *types.Type) *types.Type {
	if param.IsNatural() {
		c.errorAt(node.Span(), "natural parameter %s is not a type", node.Token.Literal)
		return nil
	}
	if len(node.Arguments) != 0 {
		c.errorAt(node.Span(), "type parameter %s takes no type arguments", node.Token.Literal)
	}
	return param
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
		return c.nominalAnnotation(node, entry.Generic)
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
