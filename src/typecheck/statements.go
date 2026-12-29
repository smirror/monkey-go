package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/types"
)

func (c *checker) statements(nodes []ast.Statement, ret *returns) *types.Type {
	return c.statementsExpected(nodes, nil, ret)
}

func (c *checker) statementsExpected(nodes []ast.Statement, expected *types.Type, ret *returns) *types.Type {
	result := types.UnitType
	for i:=0;i<len(nodes);{
		var current *types.Type
		first, _ := nodes[i].(*ast.LetStatement)
		if count := c.result.Analysis.FunctionGroups[first]; count != 0 {
			current = c.functionGroup(nodes[i:i+count], ret)
			i += count
		} else if end,decls:=ast.NominalForwardGroup(nodes,i);end>i{
			if !c.prepareForwardImports(nodes[i:end]){return nil}
			if c.nominalGroup(decls)==nil{return nil}
			for j:=i;j<end;j++{
				if ast.NominalGroupDeclaration(nodes[j]){current=types.UnitType}else{current=c.statementExpected(nodes[j],lastExpected(j,len(nodes),expected),ret)}
				if result.Kind()!=types.Never{result=current}
			}
			i=end
			continue
		}else{
			// Check unreachable code, but don't include its returns in the join.
			before := len(ret.values)
			context := lastExpected(i, len(nodes), expected)
			if result.Kind() == types.Never {
				context = nil // an unreachable tail is not a result of this block
			}
			current = c.statementExpected(nodes[i], context, ret)
			if ret.deferBody && i+1 < len(nodes) {
				c.discardInDefer(nodes[i])
			}
			if result.Kind() == types.Never {
				ret.values = ret.values[:before]
			}
			i++
		}
		if result.Kind()!=types.Never{result=current}
	}
	return result
}

func lastExpected(index, count int, expected *types.Type) *types.Type {
	if index == count-1 {
		return expected
	}
	return nil
}

func (c *checker) block(node *ast.BlockStatement, ret *returns) *types.Type {
	return c.blockExpected(node, nil, ret)
}

func (c *checker) blockExpected(node *ast.BlockStatement, expected *types.Type, ret *returns) *types.Type {
	if node == nil {
		return types.UnitType
	}
	value := c.statementsExpected(node.Statements, expected, ret)
	// Expression tails already check their context. Other tails (including
	// an empty block) produce a value too. Check it here, independently of
	// diagnostics in earlier statements, without constraining a let binding's
	// initializer to the enclosing function's return type.
	if expected != nil && value.Kind() != types.Never {
		var tail ast.Statement = node
		if count := len(node.Statements); count != 0 {
			tail = node.Statements[count-1]
		}
		if _, checked := tail.(*ast.ExpressionStatement); !checked {
			c.require(value, expected, tail.Span())
		}
	}
	return c.note(node, value)
}

func (c *checker) statementExpected(node ast.Statement, expected *types.Type, ret *returns) *types.Type {
	var typ *types.Type
	switch n := node.(type) {
	case *ast.ExpressionStatement:
		if n.Deferred {
			typ = c.deferredCall(n.Expression.(*ast.CallExpression), ret)
			if expected != nil {
				c.require(typ, expected, n.Span())
			}
		} else {
			typ = c.expression(n.Expression, expected, ret)
		}
	case *ast.LetStatement:
		if n.AssociatedType!=nil{typ=c.associatedDeclaration(n,ret)}else{typ=c.let(n,ret)}
	case *ast.DestructureStatement:
		typ = c.destructure(n, ret)
	case *ast.ReturnStatement:
		value := c.expression(n.ReturnValue, ret.expected, ret)
		if n.ReturnValue == nil && ret.expected != nil {
			c.require(value, ret.expected, n.Span())
		}
		ret.values = append(ret.values, value)
		typ = types.NeverType
	case *ast.BlockStatement:
		return c.block(n, ret)
	default:
		typ = c.declarationOrControl(n, ret)
	}
	return c.note(node, typ)
}

func (c *checker) let(node *ast.LetStatement, ret *returns) *types.Type {
	if node.Constant {
		return c.constantDeclaration(node, ret)
	}
	expected := c.annotation(node.Name.Annotation)
	if fn, ok := node.Value.(*ast.FunctionLiteral); ok {
		return c.namedFunction(node, fn, expected)
	}
	actual := c.expression(node.Value, expected, ret)
	if actual.Kind() == types.Never {
		c.bind(node.Name, actual)
		return actual
	}
	if expected != nil {
		actual = expected
	} else if node.Mutable && actual.Kind() == types.Quantified {
		actual = c.instantiate(actual,node.Value.Span())
		c.note(node.Value, actual)
	}
	c.bind(node.Name, actual)
	if c.result.Analysis.RootModuleImports[node] && actual.IsModuleNamespace() {c.activateModule(actual,node)}
	return actual
}

func (c *checker) control(node ast.Statement, ret *returns) *types.Type {
	switch n := node.(type) {
	case *ast.ForInStatement:
		return c.forLoop(n, ret)
	case *ast.WhileStatement:
		return c.whileLoop(n, ret)
	case *ast.BreakStatement, *ast.ContinueStatement:
		return types.NeverType
	default:
		c.errorAt(node.Span(), "unsupported statement %T", node)
		return nil
	}
}

func (c *checker) whileLoop(n *ast.WhileStatement, ret *returns) *types.Type {
	c.discardTailInDefer(n.Body, ret)
	c.flow = c.withoutMutableFacts(c.flow)
	var condition *types.Type
	if n.Pattern == nil {
		condition = c.expression(n.Condition, types.Bool, ret)
		_, _ = c.inFlow(c.refineCondition(n.Condition, true, c.flow), func() *types.Type {
			return c.block(n.Body, ret)
		})
	} else {
		condition = c.expression(n.Condition, nil, ret)
		if condition != nil {
			c.whilePattern(n, condition, ret)
		}
	}
	c.flow = c.withoutMutableFacts(c.flow)
	if condition.Kind() == types.Never {
		return condition
	}
	return types.UnitType
}

func (c *checker) whilePattern(n *ast.WhileStatement, subject *types.Type, ret *returns) {
	regions := matchRegions(c.solver.Resolve(subject))
	ctx := matchContext{subject: n.Condition, ret: ret, base: c.flow, refutable: n.Pattern}
	before := len(c.result.Diagnostics)
	c.checkMatchArms([]ast.MatchArm{{Pattern: n.Pattern, Body: n.Body}}, regions, ctx)
	if len(c.result.Diagnostics) != before {
		c.needElements(subject)
	}
}

func (c *checker) forLoop(node *ast.ForInStatement, ret *returns) *types.Type {
	c.discardTailInDefer(node.Body, ret)
	iterable := c.expression(node.Iterable, nil, ret)
	var element *types.Type
	switch iterable.Kind() {
	case types.Array,types.Iterator:
		element = iterable.Arguments()[0]
	case types.Range:
		element = types.I64
	case types.Never:
		element = types.NeverType
	default:
		c.needShape(iterable)
		c.errorAt(node.Iterable.Span(), "cannot iterate %s", Display(iterable))
	}
	if node.Pattern != nil {
		c.bindDestructure(node.Pattern, element, node.PatternMutable)
	} else {
		c.bind(node.Variable, element)
	}
	c.flow = c.withoutMutableFacts(c.flow)
	_, _ = c.inFlow(c.flow, func() *types.Type {
		return c.block(node.Body, ret)
	})
	if iterable.Kind() == types.Never {
		return iterable
	}
	return types.UnitType
}


func (c *checker) declarationOrControl(node ast.Statement, ret *returns) *types.Type {
	switch n := node.(type) {
	case *ast.TypeStatement:
		return c.independentType(n)
	case *ast.StructStatement:
		return c.structDeclaration(n)
	case *ast.EnumStatement:
		return c.enumDeclaration(n)
	case *ast.MethodStatement:
		return c.methodDeclaration(n)
	case *ast.InterfaceStatement:
		return c.interfaceDeclaration(n)
	case *ast.ImplStatement:
		return c.implDeclaration(n)
	default:
		return c.control(node, ret)
	}
}
