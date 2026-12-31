package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

func (c *compiler) statements(nodes []ast.Statement) {
	for i := 0; i < len(nodes); i++ {
		node := nodes[i]
		if c.failure != nil {
			return
		}
		if i != 0 {
			c.emit(bytecode.Pop, 0, node.Span())
		}
		if first, ok := node.(*ast.LetStatement); ok {
			if count := c.checked.Analysis.FunctionGroups[first]; count != 0 {
				c.functionGroup(nodes[i : i+count])
				i += count - 1
				continue
			}
		}
		c.statement(node)
	}
}

// Reserve the entire run before MakeClosure can capture a later slot.
func (c *compiler) functionGroup(nodes []ast.Statement) {
	for _, stmt := range nodes {
		n := stmt.(*ast.LetStatement)
		slot, ok := c.allocateSlot(n.Name)
		if !ok {
			return
		}
		c.emit(bytecode.Reserve, slot, n.Span())
	}
	for i, stmt := range nodes {
		n := stmt.(*ast.LetStatement)
		if i != 0 {
			c.emit(bytecode.Pop, 0, n.Span())
		}
		c.storeFunction(n, n.Value.(*ast.FunctionLiteral), c.slots[c.checked.Analysis.Declarations[n.Name]])
	}
}

func (c *compiler) storeFunction(node *ast.LetStatement, fn *ast.FunctionLiteral, slot uint32) {
	if c.nodeType(fn).Kind() == types.Quantified {
		c.declareTemplate(node, fn)
	} else {
		c.functionValue(fn)
	}
	c.emit(bytecode.Store, slot, node.Span())
}

func (c *compiler) statement(node ast.Statement) {
	switch n := node.(type) {
	case *ast.ExpressionStatement:
		c.expressionStatement(n)
	case *ast.LetStatement:
		c.declaration(n)
	case *ast.DestructureStatement:
		c.destructureDeclaration(n)
	case *ast.MethodStatement:
		c.methodDeclaration(n)
	case *ast.ImplStatement:
		c.implDeclaration(n)
	case *ast.TypeStatement, *ast.StructStatement, *ast.InterfaceStatement, *ast.EnumStatement:
		c.constant(bytecode.Literal{Kind: types.Unit}, n.Span())
	case *ast.ReturnStatement:
		c.returnStatement(n)
	case *ast.BlockStatement:
		c.block(n)
	case *ast.WhileStatement:
		c.whileLoop(n)
	case *ast.ForInStatement:
		c.forLoop(n)
	case *ast.BreakStatement:
		c.loopTransfer(n, false)
	case *ast.ContinueStatement:
		c.loopTransfer(n, true)
	default:
		c.fail(node, "unsupported compiled statement %T", node)
	}
}

func (c *compiler) returnStatement(n *ast.ReturnStatement) {
	if n.ReturnValue == nil {
		c.constant(bytecode.Literal{Kind: types.Unit}, n.Span())
	} else {
		c.expression(n.ReturnValue)
	}
	c.emit(bytecode.Return, 0, n.Span())
}

func (c *compiler) block(node *ast.BlockStatement) {
	if len(node.Statements) == 0 {
		c.constant(bytecode.Literal{Kind: types.Unit}, node.Span())
		return
	}
	for _, stmt := range node.Statements {
		if expr, ok := stmt.(*ast.ExpressionStatement); ok && expr.Deferred {
			c.emit(bytecode.OpDeferEnter, 0, node.Span())
			c.deferDepth++
			c.statements(node.Statements)
			c.deferDepth--
			c.emit(bytecode.OpDeferLeave, 0, node.Span())
			return
		}
	}
	c.statements(node.Statements)
}

func (c *compiler) declaration(node *ast.LetStatement) {
	slot, ok := c.allocateSlot(node.Name)
	if !ok {
		return
	}
	value := node.Value
	if node.Constant {
		var ok bool
		value, ok = c.checked.ConstantInitializer(node)
		if !ok {
			c.fail(node, "missing checked constant initializer")
			return
		}
	}
	if fn, ok := value.(*ast.FunctionLiteral); ok {
		c.emit(bytecode.Reserve, slot, node.Span())
		c.storeFunction(node, fn, slot)
		return
	}
	c.expression(value)
	c.emit(bytecode.Bind, slot, node.Span())
}

func (c *compiler) slot(name *ast.Identifier) (uint32, bool) {
	id := c.checked.Analysis.References[name].Binding
	slot, ok := c.slots[id]
	if !ok {
		c.fail(name, "binding %s is not available in this compiled source unit", name.Value)
	}
	return slot, ok
}
