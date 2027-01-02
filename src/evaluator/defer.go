package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/token"
)

// Only the outer call is delayed. Receiver lookup, specialization and argument
// evaluation use the ordinary dispatch path, including call-by-name bindings.
type callSite struct {
	*ast.CallExpression
	pending *deferredCall
}

type deferredCall struct {
	call *ast.CallExpression
	run  func() object.Object
}

func (site callSite) invoke(function object.Object, args []object.Object) object.Object {
	if site.pending != nil {
		call := site.CallExpression
		site.pending.run = func() object.Object { return invokeResolved(call, function, args) }
		return UNIT
	}
	return invokeResolved(site.CallExpression, function, args)
}

func invokeResolved(call *ast.CallExpression, function object.Object, args []object.Object) object.Object {
	literal, _ := call.Function.(*ast.FunctionLiteral)
	value := applyCallable(function, args, literal != nil && literal.DeferBody)
	if traceFunctionCall(function, len(args)) {
		return withCallFrame(value, call)
	}
	return value
}

// Lowered calls and intrinsics have their own application logic.
func (site callSite) intrinsic(run func() object.Object) object.Object {
	if site.pending == nil {
		return run()
	}
	site.pending.run = run
	return UNIT
}

type deferredCalls []deferredCall

func (stack *deferredCalls) register(stmt *ast.ExpressionStatement, env *object.Environment) object.Object {
	call, ok := stmt.Expression.(*ast.CallExpression)
	if !ok {
		return withErrorSpan(newError("defer requires a call"), stmt.Span())
	}
	pending := deferredCall{call: call}
	value := evalCallExpression(callSite{call, &pending}, env)
	if isEvaluationExit(value) {
		return withErrorSpan(value, call.Span())
	}
	if pending.run == nil {
		return withErrorSpan(newError("invalid deferred call"), call.Span())
	}
	*stack = append(*stack, pending)
	return UNIT
}

// A block owns its stack, even if a loop reuses the block's environment.
// Preserve the already evaluated result or control signal unless cleanup fails.
func (stack deferredCalls) unwind(result object.Object, env *object.Environment) object.Object {
	for i := len(stack) - 1; i >= 0; i-- {
		pending := stack[i]
		if env.Cleanup != nil {
			_, failing := result.(*object.Error)
			env.Cleanup(pending.call.Span(), failing)
		}
		value := pending.run()
		if _, ok := value.(*object.Unit); ok {
			continue
		}
		failure, ok := value.(*object.Error)
		if !ok {
			failure = newError("deferred call must return Unit")
		}
		failure = withErrorSpan(failure, pending.call.Span()).(*object.Error)
		if primary, ok := result.(*object.Error); ok {
			failure = object.CombineDeferredErrors(primary, failure)
		}
		result = failure
	}
	return result
}

// Match checked discard contexts. A binding or assignment retains the Result,
// and the value of an ordinary block tail belongs to its surrounding expression.
func checkDeferDiscard(stmt ast.Statement, value object.Object) object.Object {
	if _, ok := value.(*object.Result); !ok {
		return value
	}
	expr, ok := stmt.(*ast.ExpressionStatement)
	if !ok || expr.Deferred {
		return value
	}
	if op, ok := expr.Expression.(*ast.InfixExpression); ok && token.IsAssignment(op.Operator) {
		return value
	}
	return withErrorSpan(newError("cannot implicitly discard Result in a defer block"), stmt.Span())
}
