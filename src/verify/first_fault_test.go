package verify

import (
	"fmt"
	"monkey-go/src/ast"
)

// The verifier already computes value and safety. On an unsafe path
// distinguish zero division from overflow in the order the operands run.
type faultOrder struct {
	*encoder
	env bindings
}

const overflowOutcome = "(fault 101)"

func (e *encoder) sourceOutcome(target function, args []term) (string, error) {
	if !scalarSignature(target) {
		return "", fmt.Errorf("expected f(x:i64) -> i64")
	}
	body, err := e.apply(target, args)
	if err != nil {
		return "", err
	}
	order := faultOrder{e, bindings{e.analysis.Declarations[target.node.Parameters[0]]: args[0]}}
	failure, err := order.cause(target.node.Body)
	if err != nil {
		return "", err
	}
	return app("ite", body.safe, app("ok", body.value), failure), nil
}

func (m faultOrder) cause(node ast.Node) (string, error) {
	switch n := node.(type) {
	case *ast.BlockStatement:
		expr, err := singleExpression(n)
		if err != nil {
			return "", err
		}
		return m.cause(expr)
	case *ast.IfExpression:
		return m.branchCause(n)
	case *ast.InfixExpression:
		return m.binaryCause(n)
	case *ast.PrefixExpression:
		return m.before(n.Right, overflowOutcome)
	case *ast.Identifier, *ast.IntegerLiteral, *ast.Boolean:
		return overflowOutcome, nil
	}
	return "", fmt.Errorf("unsupported failure semantics for %T", node)
}

func (m faultOrder) before(child ast.Expression, next string) (string, error) {
	value, err := m.expression(child, m.env)
	if err != nil {
		return "", err
	}
	failed, err := m.cause(child)
	if err != nil {
		return "", err
	}
	if failed == next || value.safe == "true" {
		return next, nil
	}
	return app("ite", value.safe, next, failed), nil
}

func (m faultOrder) binaryCause(n *ast.InfixExpression) (string, error) {
	own := overflowOutcome
	if n.Operator == "/" {
		divisor, err := m.expression(n.Right, m.env)
		if err != nil {
			return "", err
		}
		own = app("ite", app("=", divisor.value, "0"), "(fault 102)", overflowOutcome)
	}
	right, err := m.before(n.Right, own)
	if err != nil {
		return "", err
	}
	return m.before(n.Left, right)
}

func (m faultOrder) branchCause(n *ast.IfExpression) (string, error) {
	cond, err := m.expression(n.Condition, m.env)
	if err != nil {
		return "", err
	}
	yes, err := m.cause(n.Consequence)
	if err != nil {
		return "", err
	}
	no, err := m.cause(n.Alternative)
	if err != nil {
		return "", err
	}
	return m.before(n.Condition, app("ite", cond.value, yes, no))
}
