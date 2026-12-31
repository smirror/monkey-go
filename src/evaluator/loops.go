package evaluator

import (
	"monkey-go/src/ast"
	"monkey-go/src/object"
	"monkey-go/src/token"
)

// Loop control is internal to evaluation; only the target loop consumes it.
// Public Eval and function calls reject signals that reach their boundary.
type loopControl struct {
	keyword string
	span    token.Span
	label   ast.LoopLabel
}

func (c *loopControl) Type() object.ObjectType { return "LOOP_CONTROL" }
func (c *loopControl) Inspect() string         { return c.keyword }

func (c *loopControl) boundaryError() object.Object {
	if c.label.Present() {
		return withErrorSpan(newError("%s target loop is not active: %s", c.keyword, c.label.Name()), c.span)
	}
	return withErrorSpan(newError("%s outside loop", c.keyword), c.span)
}

func (c *loopControl) targets(label ast.LoopLabel) bool {
	return !c.label.Present() || c.label.Matches(label)
}

// The iterable is evaluated once in the outer scope, before the loop variable
// shadows any identifier with the same name.
func evalForInStatement(stmt *ast.ForInStatement, outer *object.Environment) object.Object {
	value := eval(stmt.Iterable, outer)
	if isEvaluationExit(value) {
		return value
	}
	if value == nil {
		return newError("object is not iterable: <nil>")
	}
	iterable, ok := value.(object.Iterable)
	if !ok {
		return withErrorSpan(newError("object is not iterable: %s", value.Type()), stmt.Iterable.Span())
	}

	iter := iterable.Iterator()
	var scope object.IterationScope
	for {
		element, more := iter.Next()
		if !more {
			return UNIT
		}
		if isEvaluationExit(element) {
			return element
		}
		env := scope.Next(outer, stmt.Variable, element)
		if stmt.Pattern != nil {
			bound := bindDestructuredValue(stmt.Pattern, element, env, stmt.PatternMutable, stmt.ResolvedBindings)
			if isEvaluationExit(bound) {
				return withErrorSpan(bound, stmt.Pattern.Span())
			}
		}
		result, exit := evalLoopBody(stmt.Body, env, stmt.Label)
		if exit {
			return result
		}
	}
}

// Each condition uses the outer scope. Each iteration has fresh local
// bindings, matching for-in, so captured loop locals cannot change retroactively.
func evalWhileStatement(stmt *ast.WhileStatement, outer *object.Environment) object.Object {
	var scope object.IterationScope
	for {
		condition := eval(stmt.Condition, outer)
		if isEvaluationExit(condition) {
			return condition
		}
		env, exit := whileScope(stmt.Pattern, condition, outer, &scope)
		if exit != nil {
			return exit
		}
		if result, exit := evalLoopBody(stmt.Body, env, stmt.Label); exit {
			return result
		}
	}
}

func whileScope(pattern *ast.Pattern, subject object.Object, outer *object.Environment, scope *object.IterationScope) (*object.Environment, object.Object) {
	if pattern == nil && !isTruthy(subject) {
		return nil, UNIT
	}
	local := scope.Next(outer, nil, nil)
	if pattern == nil {
		return local, nil
	}
	matched, failure := matchArmValue(pattern, subject, local)
	if failure != nil {
		return nil, failure
	}
	if !matched {
		return nil, UNIT
	}
	return local, nil
}

// A continue finishes the current body; a break finishes this loop. A return
// or error propagates unchanged, while the loop ignores ordinary body values.
func evalLoopBody(body *ast.BlockStatement, env *object.Environment, label ast.LoopLabel) (object.Object, bool) {
	result := evalBlockStatement(body, env, effectBlock)
	if control, ok := result.(*loopControl); ok {
		if !control.targets(label) {
			return control, true
		}
		return UNIT, control.keyword == "break"
	}
	return result, isLoopExit(result)
}

func isEvaluationExit(value object.Object) bool {
	if _, ok := value.(*loopControl); ok {
		return true
	}
	return isLoopExit(value)
}

func isLoopExit(value object.Object) bool {
	if value == nil {
		return false
	}
	return isError(value) || value.Type() == object.RETURN_VALUE_OBJ
}
