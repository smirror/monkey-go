package typecheck

import (
	"monkey-go/src/ast"
	"monkey-go/src/token"
	"monkey-go/src/types"
)

// Unresolved operator overloads stay monomorphic. A later use may bind
// the operands, but no unchecked operator reaches either execution engine.
type pendingOperator struct {
	node                ast.Expression
	op                  string
	left, right, result *types.Type
}

func (c *checker) openOperand(t *types.Type) bool {
	switch t.Kind() {
	case types.Variable:
		return !c.solver.IsRigid(t.ID())
	case types.Union:
		for _, a := range t.Arguments() {
			if c.openOperand(a) {
				return true
			}
		}
	}
	return false
}

func (c *checker) delayBinary(n *ast.InfixExpression, op string, x, y *types.Type) *types.Type {
	var result *types.Type
	switch op {
	case "<", "<=", ">", ">=":
		result = types.Bool
	default:
		if types.Equal(x, y) {
			result = x
		} else {
			result = types.FreshVariable()
		}
	}
	c.pendingOperators = append(c.pendingOperators, pendingOperator{n, op, x, y, result})
	return result
}

func (c *checker) valueUnary(node *ast.PrefixExpression, right *types.Type) *types.Type {
	if c.openOperand(right) {
		c.pendingOperators = append(c.pendingOperators, pendingOperator{node, node.Operator, nil, right, right})
		return right
	}
	operation, err := types.Unary(node.Operator, right)
	if err != nil {
		c.errorAt(node.Span(), "operator %s is not defined for %s", node.Operator, Display(right))
		return nil
	}
	return operation.Result
}

func (c *checker) excludeOperands(free map[types.ID]bool, pending pendingOperator) {
	for _, operand := range []*types.Type{pending.left, pending.right, pending.result} {
		for id := range types.FreeVariables(c.solver.Resolve(operand)) {
			delete(free, id)
		}
	}
}

func (c *checker) solveOperators() {
	for len(c.pendingOperators) != 0 {
		pending := c.pendingOperators
		remaining := pending[:0]
		c.pendingOperators = nil
		for _, p := range pending {
			if !c.resolveOperator(p) {
				remaining = append(remaining, p)
			}
		}
		c.pendingOperators = remaining
		if len(pending) == len(remaining) {
			return
		}
	}
}

func (c *checker) finishOperators() {
	c.solveOperators()
	for _, p := range c.pendingOperators {
		c.errorAt(p.node.Span(), "cannot infer operand types for %s; annotate ambiguous operands", p.op)
	}
}

func (c *checker) resolveUnary(p pendingOperator, right *types.Type) bool {
	if c.openOperand(right) {
		return false
	}
	c.valueUnary(p.node.(*ast.PrefixExpression), right)
	return true
}

func (c *checker) resolveOperator(p pendingOperator) bool {
	c.constrainResult(p)
	right := c.scalarOperand(p.right)
	if p.left == nil {
		return c.resolveUnary(p, right)
	}
	left := c.scalarOperand(p.left)
	if c.openOperand(left) || c.openOperand(right) {
		return false
	}
	n := p.node.(*ast.InfixExpression)
	// A recursive operand can resolve to Never after overload collection.
	// It cannot supply a value, but the other operand must still admit
	// this operator (e.g. no instantiation can make x + true valid).
	if left.Kind() == types.Never || right.Kind() == types.Never {
		other := right
		if right.Kind() == types.Never {
			other = left
		}
		if other.Kind() != types.Never {
			if _, err := types.Binary(p.op, other, other); err != nil {
				c.errorAt(n.Span(), "operator %s is not defined for %s", p.op, Display(other))
				return true
			}
		}
	}
	left = c.fitOperand(n.Left, p.op, left, right)
	right = c.fitOperand(n.Right, p.op, right, left)
	result := c.binary(n, p.op, left, right)
	if result != nil && c.solver.Unify(result, p.result) != nil {
		c.errorAt(n.Span(), "cannot assign %s to %s", Display(result), Display(c.solver.Resolve(p.result)))
	}
	return true
}

// A scalar operation cannot consume a heterogeneous union. In a recursive
// branch the result may be the join of a concrete base case and a variable.
func (c *checker) scalarOperand(value *types.Type) *types.Type {
	t := c.solver.Resolve(value)
	if t.Kind() != types.Union || !c.openOperand(t) {
		return t
	}
	members := t.Arguments()
	trial := c.solver
	for _, v := range members[1:] {
		if trial.Unify(members[0], v) != nil {
			return t
		}
	}
	c.solver = trial
	return c.solver.Resolve(t)
}

// Refit only pure literals. Expressions with effects are never revisited.
func (c *checker) fitOperand(expr ast.Expression, op string, original, other *types.Type) *types.Type {
	var hint *types.Type
	switch op {
	case "<", "<=", ">", ">=":
		hint = comparisonLiteralHint(expr, other)
	default:
		if token.IsBitwise(op) {
			hint = bitHint(expr, other)
		} else {
			hint = numericOperandHint(expr, other)
		}
	}
	if hint == nil || types.Equal(hint, original) {
		return original
	}
	return c.expression(expr, hint, nil)
}

// Mixed default-width arithmetic can produce f64 from either i64 or f64.
// Every other value-producing overload preserves both operand types.
func (c *checker) constrainResult(p pendingOperator) {
	result := c.solver.Resolve(p.result)
	switch result.Kind() {
	case types.Integer, types.Defined, types.String:
	case types.Float:
		if types.Equal(result, types.F64) {
			return
		}
	default:
		return
	}
	for _, operand := range []*types.Type{p.left, p.right} {
		if t := c.solver.Resolve(operand); t.Kind() == types.Variable {
			// Rigid variables remain unbound and fail overload resolution.
			_ = c.solver.Unify(t, result)
		}
	}
}
