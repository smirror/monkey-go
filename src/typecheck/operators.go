package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

func (c *checker) infix(node *ast.InfixExpression, expected *types.Type, ret *returns) *types.Type {
	switch {
	case token.IsBitwise(node.Operator):
		left, right := c.bitwiseOperands(node, expected, ret)
		return c.binary(node, node.Operator, left, right)
	case token.IsAssignment(node.Operator):
		return c.assignment(node, ret)
	case token.IsLogical(node.Operator):
		return c.logicalOperands(node, ret)
	default:
		left,right := c.binaryOperands(node,ret)
		return c.binary(node, node.Operator, left, right)
	}
}

func (c *checker) binary(node *ast.InfixExpression, operator string, left, right *types.Type) *types.Type {
	if left == nil || right == nil {
		return nil
	}
	if left.Kind() == types.Never {
		return left
	}
	if operator == "&&" || operator == "||" {
		return c.recordOperation(node, types.Operation{Result: types.Bool, Evaluation: types.ShortCircuit})
	}
	if right.Kind() == types.Never {
		return right
	}
	return c.valueBinary(node, operator, left, right)
}

func (c *checker) valueBinary(node *ast.InfixExpression, operator string, left, right *types.Type) *types.Type {
	if genericEquality(operator, left, right) {
		return c.recordOperation(node, types.Operation{Result: types.Bool})
	}
	op, err := types.Binary(operator, left, right)
	if err != nil {
		if c.openOperand(left) || c.openOperand(right) {
			return c.delayBinary(node, operator, left, right)
		}
		c.errorAt(node.Span(), "operator %s is not defined for %s and %s%s", operator, Display(left), Display(right), operatorHint(left, right))
		return nil
	}
	return c.recordOperation(node, op)
}

func genericEquality(operator string, left, right *types.Type) bool {
	if operator != "==" && operator != "!=" {
		return false
	}
	return !types.Concrete(left) || !types.Concrete(right)
}

func (c *checker) recordOperation(node *ast.InfixExpression, op types.Operation) *types.Type {
	c.result.Operations[node] = op
	return op.Result
}

func (c *checker) assignment(node *ast.InfixExpression, ret *returns) *types.Type {
	path := ast.AssignmentPathOf(node.Left)
	name := path.Root
	if name == nil {
		return nil // Name resolver reports invalid targets.
	}
	id := c.result.Analysis.References[name].Binding
	target := c.solver.Resolve(c.bindings[id])
	read := c.read(name)
	c.note(name, read)
	// A write invalidates the fact in the *current* flow map, including
	// when the right operand has replaced the map at a branch join.
	defer func() { delete(c.flow, id) }()
	if len(path.Steps) != 0 {
		return c.pathAssignment(node, path, read, ret)
	}
	return c.assignValue(node, read, target, ret)
}

func (c *checker) assignValue(node *ast.InfixExpression, read, target *types.Type, ret *returns) *types.Type {
	if node.Operator == token.ASSIGN {
		right := c.expression(node.Right, target, ret)
		if right.Kind() == types.Never {
			return right
		}
		return target
	}
	operator := token.CompoundOperator(node.Operator)
	hint := numericOperandHint(node.Right, read)
	if token.IsBitwise(operator) {
		hint = bitHint(node.Right, read)
	}
	right := c.expression(node.Right, hint, ret)
	value := c.binary(node, operator, read, right)
	c.require(value, target, node.Span())
	if value.Kind() == types.Never {
		return value
	}
	return target
}

func (c *checker) logicalOperands(node *ast.InfixExpression, ret *returns) *types.Type {
	left := c.expression(node.Left, types.Bool, ret)
	take := node.Operator == token.AND
	evaluate := c.refineCondition(node.Left, take, c.flow)
	skip := c.refineCondition(node.Left, !take, c.flow)
	right, after := c.inFlow(evaluate, func() *types.Type {
		return c.expression(node.Right, types.Bool, ret)
	})
	c.flow = flowAfterLogical(node, flowBranch{right, after}, skip)
	if right.Kind() == types.Never && evaluatesRight(node) {
		return right
	}
	return c.binary(node, node.Operator, left, right)
}

func evaluatesRight(node *ast.InfixExpression) bool {
	left, ok := node.Left.(*ast.Boolean)
	return ok && left.Value == (node.Operator == token.AND)
}

func flowAfterLogical(node *ast.InfixExpression, evaluated flowBranch, skipped flowFacts) flowFacts {
	if _, literal := node.Left.(*ast.Boolean); literal {
		if evaluatesRight(node) {
			return evaluated.facts
		}
		return skipped
	}
	return mergeNormalFlow(evaluated, flowBranch{types.Bool, skipped})
}

func (c *checker) binaryOperands(node *ast.InfixExpression,ret *returns) (*types.Type,*types.Type) {
	switch node.Operator {
	case "+","-","*","/","%":
		if scalarLiteral(node.Left) && !scalarLiteral(node.Right) {
			// Only a pure literal is checked second. Runtime evaluation
			// order is unchanged; the right operand is never checked twice.
			right:=c.expression(node.Right,nil,ret)
			left:=c.expression(node.Left,numericOperandHint(node.Left,right),ret)
			return left,right
		}
		left:=c.expression(node.Left,nil,ret)
		right:=c.expression(node.Right,numericOperandHint(node.Right,left),ret)
		return left,right
	case "==","!=","<","<=",">",">=":
		// Wide literal comparison uses the exact represented integer,
		// never contextual narrowing or float rounding.
		if scalarLiteral(node.Left) && !scalarLiteral(node.Right) {
			right:=c.expression(node.Right,nil,ret)
			left:=c.expression(node.Left,comparisonLiteralHint(node.Left,right),ret)
			return left,right
		}
		left:=c.expression(node.Left,nil,ret)
		right:=c.expression(node.Right,comparisonLiteralHint(node.Right,left),ret)
		return left,right
	default:
		return c.expression(node.Left,nil,ret),c.expression(node.Right,nil,ret)
	}
}

func comparisonLiteralHint(expr ast.Expression,other *types.Type) *types.Type {
	if fitsDefinedLiteral(expr,other){return other}
	if types.RuntimeNumeric(other) {return wideLiteralHint(expr)}
	return nil
}
