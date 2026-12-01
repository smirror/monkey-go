package semantic

import (
	"fmt"
	"maps"
	"monkey-go/ast"
	"monkey-go/diagnostic"
	"monkey-go/types"
)

// TypeDiagnosticKind distinguishes static type failures from name resolution.
const TypeDiagnosticKind diagnostic.Kind = "type"

// Check resolves and checks a successfully parsed, macro-expanded program.
// It never evaluates source, invokes a builtin, or opens a module. Next is
// available only on success; execution/session reconciliation is separate.
func Check(program *ast.Program, previous *State) *Analysis {
	result := Resolve(program, previous)
	if len(result.Diagnostics) != 0 {
		return result
	}
	maps.Copy(result.BindingTypes, result.Next.bindingTypes)
	result.BindingSchemes = maps.Clone(result.Next.bindingSchemes)
	result.Operations = make(map[ast.Node]types.Operation)
	result.CallModes = make(map[*ast.CallExpression][]ArgumentMode)
	c := checker{result: result, genericBindings: rootGenericBindings(result)}
	scope := &returnTypes{}
	normal := c.statements(program.Statements, nil, scope)
	result.ResultType = scope.join(normal)
	c.finishResult(program)
	result.Types[program] = result.ResultType
	if len(result.Diagnostics) != 0 {
		result.Next = nil
		return result
	}
	for id := range result.Next.bindings {
		if typ := result.BindingTypes[id]; typ != nil {
			result.Next.bindingTypes[id] = typ
		}
		if scheme, ok := result.BindingSchemes[id]; ok {
			result.Next.bindingSchemes[id] = scheme
		}
	}
	return result
}

type checker struct {
	result *Analysis
	genericBindings map[BindingID]bool
}

type returnTypes struct {
	expected *types.Type
	values   []*types.Type
}

func (r *returnTypes) join(normal *types.Type) *types.Type {
	return joinTypes(append(r.values, normal)...)
}

func joinTypes(members ...*types.Type) *types.Type {
	result, _ := types.Join(members...)
	return result
}

func applyType(kind types.Kind, args ...*types.Type) *types.Type {
	result, _ := types.Apply(kind, args...)
	return result
}

func (c *checker) error(node ast.Node, format string, args ...any) *types.Type {
	c.result.Diagnostics = append(c.result.Diagnostics, diagnostic.Diagnostic{
		Kind: TypeDiagnosticKind, Span: node.Span(), Message: fmt.Sprintf(format, args...),
	})
	return nil
}

func (c *checker) require(node ast.Node, actual, expected *types.Type) bool {
	if actual == nil || expected == nil {
		return false
	}
	if !types.Equal(actual, expected) && actual.Kind() != types.Never && !types.Assignable(actual, expected) {
		c.error(node, "expected %s, got %s", types.SourceString(expected), types.SourceString(actual))
		return false
	}
	return true
}

func (c *checker) bind(name *ast.Identifier, typ *types.Type) {
	if typ != nil {
		id := c.result.Declarations[name]
		c.result.BindingTypes[id] = typ
		c.result.Types[name] = typ
	}
}

func (c *checker) statements(nodes []ast.Statement, expected *types.Type, scope *returnTypes) *types.Type {
	normal := types.UnitType
	for i, node := range nodes {
		var tail *types.Type
		if i == len(nodes)-1 {
			tail = expected
		}
		value := c.statement(node, tail, scope)
		// Check unreachable source for diagnostics, but never let it restore
		// normal completion after an unconditional control-flow exit.
		if normal.Kind() != types.Never {
			normal = value
		}
	}
	return normal
}

func (c *checker) block(node *ast.BlockStatement, expected *types.Type, scope *returnTypes) *types.Type {
	if node == nil {
		return types.UnitType
	}
	result := c.statements(node.Statements, expected, scope)
	c.result.Types[node] = result
	return result
}

func (c *checker) statement(node ast.Statement, expected *types.Type, scope *returnTypes) *types.Type {
	var result *types.Type
	switch node := node.(type) {
	case *ast.ExpressionStatement:
		result = c.expression(node.Expression, expected, scope)
	case *ast.LetStatement:
		result = c.let(node, scope)
	case *ast.BlockStatement:
		result = c.block(node, expected, scope)
	case *ast.ReturnStatement:
		value := c.expression(node.ReturnValue, scope.expected, scope)
		if scope.expected != nil {
			c.require(node, value, scope.expected)
		}
		if value != nil && value.Kind() != types.Never {
			scope.values = append(scope.values, value)
		}
		result = types.NeverType
	case *ast.ForInStatement:
		result = c.forLoop(node, scope)
	case *ast.WhileStatement:
		result = c.whileLoop(node, scope)
	case *ast.BreakStatement, *ast.ContinueStatement:
		result = types.NeverType
	default:
		result = c.error(node, "unsupported typed statement %T", node)
	}
	c.result.Types[node] = result
	return result
}

func (c *checker) let(node *ast.LetStatement, scope *returnTypes) *types.Type {
	expected := c.annotation(node.Name.Annotation)
	var value *types.Type
	if fn, ok := node.Value.(*ast.FunctionLiteral); ok {
		value = c.function(fn, expected, c.result.Declarations[node.Name])
		c.result.Types[fn] = value
	} else {
		value = c.expression(node.Value, expected, scope)
	}
	if expected != nil {
		c.require(node.Value, value, expected)
		c.bind(node.Name, expected)
	} else if id := c.result.Declarations[node.Name]; c.genericBindings[id] && value.Kind() == types.Function && !types.Concrete(value) {
		scheme, err := types.QuantifyFunction(value)
		if err != nil {
			return c.error(node, "%s", err)
		}
		c.result.BindingSchemes[id] = scheme
		c.result.Types[node.Name] = value
	} else {
		c.bind(node.Name, value)
	}
	return value
}

func (c *checker) forLoop(node *ast.ForInStatement, scope *returnTypes) *types.Type {
	iterable := c.expression(node.Iterable, nil, scope)
	switch iterable.Kind() {
	case types.Range:
		c.bind(node.Variable, types.I64)
	case types.Array:
		c.bind(node.Variable, iterable.Arguments()[0])
	case types.Never:
		c.bind(node.Variable, types.NeverType)
	case types.Invalid:
		// The iterable already has a diagnostic.
	default:
		c.error(node.Iterable, "not iterable: %s", types.SourceString(iterable))
	}
	c.block(node.Body, nil, scope)
	if iterable.Kind() == types.Never {
		return iterable
	}
	return types.UnitType
}

func (c *checker) whileLoop(node *ast.WhileStatement, scope *returnTypes) *types.Type {
	condition := c.expression(node.Condition, types.Bool, scope)
	c.require(node.Condition, condition, types.Bool)
	c.block(node.Body, nil, scope)
	if condition.Kind() == types.Never {
		return condition
	}
	return types.UnitType
}
