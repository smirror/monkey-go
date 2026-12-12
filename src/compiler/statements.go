package compiler

import (
	"monkey-go/src/ast"
	"monkey-go/src/bytecode"
	"monkey-go/src/types"
)

func (c *compiler) statements(nodes []ast.Statement) {
	for i, node := range nodes {
		if c.failure != nil {
			return
		}
		if i != 0 {
			c.emit(bytecode.Pop, 0, node.Span())
		}
		if d,ok:=node.(*ast.LetStatement);ok {
			if fn,ok:=d.Value.(*ast.FunctionLiteral);ok {
				if c.frame!=0||i==len(nodes)-1{c.fail(d,"compiled function declaration requires a following statement in root scope");return}
				c.functionDeclaration(d,fn)
				continue
			}
		}
		c.statement(node)
	}
}

func (c *compiler) statement(node ast.Statement) {
	switch n := node.(type) {
	case *ast.ExpressionStatement:
		c.expression(n.Expression)
	case *ast.LetStatement:
		c.declaration(n)
	case *ast.TypeAliasStatement:
		c.constant(bytecode.Literal{Kind:types.Unit},n.Span())
	case *ast.ReturnStatement:
		if n.ReturnValue == nil {
			c.constant(bytecode.Literal{Kind: types.Unit}, n.Span())
		} else {
			c.expression(n.ReturnValue)
		}
		c.emit(bytecode.Return, 0, n.Span())
	case *ast.BlockStatement:
		c.block(n)
	case *ast.WhileStatement:
		c.whileLoop(n)
	case *ast.ForInStatement:
		c.forLoop(n)
	case *ast.BreakStatement:
		c.loopTransfer(n,false)
	case *ast.ContinueStatement:
		c.loopTransfer(n,true)
	default:
		c.fail(node, "unsupported compiled statement %T", node)
	}
}

func (c *compiler) block(node *ast.BlockStatement) {
	if len(node.Statements) == 0 {
		c.constant(bytecode.Literal{Kind: types.Unit}, node.Span())
		return
	}
	c.statements(node.Statements)
}

func (c *compiler) declaration(node *ast.LetStatement) {
	slot,ok:=c.allocateSlot(node.Name)
	if !ok{return}
	value := node.Value
	if node.Constant {
		var ok bool
		value, ok = c.checked.ConstantInitializer(node)
		if !ok {
			c.fail(node, "missing checked constant initializer")
			return
		}
	}
	c.expression(value)
	c.emit(bytecode.Store, slot, node.Span())
}

func (c *compiler) slot(name *ast.Identifier) (uint32, bool) {
	id := c.checked.Analysis.References[name].Binding
	slot, ok := c.slots[id]
	if !ok {
		c.fail(name, "binding %s is not available in this compiled source unit", name.Value)
	}
	return slot, ok
}
