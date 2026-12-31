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
		left, right := c.binaryOperands(node, ret)
		return c.binary(node, node.Operator, left, right)
	}
}

func (c *checker) binary(node *ast.InfixExpression, operator string, left, right *types.Type) *types.Type {
	if left == nil || right == nil {
		return nil
	}
	if token.IsLogical(operator) {
		if left.Kind() == types.Never {
			return left
		}
		return c.recordOperation(node, types.Operation{Result: types.Bool, Evaluation: types.ShortCircuit})
	}
	if left.Kind() == types.Never || right.Kind() == types.Never {
		return c.nonReturningBinary(node, operator, left, right)
	}
	return c.valueBinary(node, operator, left, right)
}

// Check the remaining operand whether Never was known immediately or only
// after solving recursive calls. No missing value can make x + true valid.
func (c *checker) nonReturningBinary(node *ast.InfixExpression, operator string, left, right *types.Type) *types.Type {
	other := left
	if left.Kind() == types.Never {
		other = right
	}
	// Equality needs no overload constraint on an unknown counterpart.
	// Queuing one here would prevent generalization of its type variable.
	if other.Kind() == types.Never || genericEquality(operator, left, right) {
		return types.NeverType
	}
	if c.openOperand(other) {
		c.pendingOperators = append(c.pendingOperators, pendingOperator{node, operator, left, right, types.NeverType})
	} else if _, err := types.Binary(operator, other, other); err != nil {
		c.errorAt(node.Span(), "operator %s is not defined for %s", operator, Display(other))
		return nil
	}
	return types.NeverType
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
	mode := rightEvaluation(node)
	if left.Kind() == types.Never {
		mode = rightSkipped
	}
	// Check skipped syntax, but do not export its returns or flow facts.
	if mode == rightSkipped && ret != nil {
		ret = &returns{expected: ret.expected, contract: ret.contract}
	}
	right, after := c.inFlow(evaluate, func() *types.Type {
		return c.expression(node.Right, types.Bool, ret)
	})
	c.flow = flowAfterLogical(mode, flowBranch{right, after}, skip)
	if right.Kind() == types.Never && mode == rightRequired {
		return right
	}
	return c.binary(node, node.Operator, left, right)
}

type rightMode uint8

const (
	rightConditional rightMode = iota
	rightRequired
	rightSkipped
)

// Classify the right operand after the left one completes. Only literal
// booleans are decisive here; do not fold constants or inspect flow facts.
func rightEvaluation(node *ast.InfixExpression) rightMode {
	if !token.IsLogical(node.Operator) {
		return rightRequired
	}
	left, ok := node.Left.(*ast.Boolean)
	if !ok {
		return rightConditional
	}
	if left.Value == (node.Operator == token.AND) {
		return rightRequired
	}
	return rightSkipped
}

func flowAfterLogical(mode rightMode, evaluated flowBranch, skipped flowFacts) flowFacts {
	switch mode {
	case rightRequired:
		return evaluated.facts
	case rightSkipped:
		return skipped
	default:
		return mergeNormalFlow(evaluated, flowBranch{types.Bool, skipped})
	}
}

func (c *checker) binaryOperands(node *ast.InfixExpression, ret *returns) (*types.Type, *types.Type) {
	switch node.Operator {
	case "+", "-", "*", "/", "%":
		if scalarLiteral(node.Left) && !scalarLiteral(node.Right) {
			// Only a pure literal is checked second. Runtime evaluation
			// order is unchanged; the right operand is never checked twice.
			right := c.expression(node.Right, nil, ret)
			left := c.expression(node.Left, numericOperandHint(node.Left, right), ret)
			return left, right
		}
		left := c.expression(node.Left, nil, ret)
		right := c.expression(node.Right, numericOperandHint(node.Right, left), ret)
		return left, right
	case "==", "!=", "<", "<=", ">", ">=":
		// Wide literal comparison uses the exact represented integer,
		// never contextual narrowing or float rounding.
		if scalarLiteral(node.Left) && !scalarLiteral(node.Right) {
			right := c.expression(node.Right, nil, ret)
			left := c.expression(node.Left, comparisonLiteralHint(node.Left, right), ret)
			return left, right
		}
		left := c.expression(node.Left, nil, ret)
		right := c.expression(node.Right, comparisonLiteralHint(node.Right, left), ret)
		return left, right
	default:
		return c.expression(node.Left, nil, ret), c.expression(node.Right, nil, ret)
	}
}

func comparisonLiteralHint(expr ast.Expression, other *types.Type) *types.Type {
	if fitsDefinedLiteral(expr, other) {
		return other
	}
	if types.RuntimeNumeric(other) {
		return wideLiteralHint(expr)
	}
	return nil
}
